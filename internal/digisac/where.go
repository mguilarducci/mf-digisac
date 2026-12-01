package digisac

import (
	"net/url"
	"strconv"
)

// Where is the filter of a list route, as the API's where (Sequelize on
// Postgres) reads it: every condition of All holds and, when Any has some,
// at least one of Any. The domain declares one Where per kind of record and
// both sends it with a list and checks a record read alone with Keeps, so
// the two never disagree. A column holds at most one condition of each
// operator in All.
type Where struct {
	All []Cond
	Any []Cond
}

// Cond is one condition of a Where on one column. Eq, In and NotIn make
// one.
type Cond struct {
	column string
	op     op
	values []string
}

type op string

const (
	opEq    op = ""
	opIn    op = "$in"
	opNotIn op = "$notIn"
)

// Eq is column = value.
func Eq(column, value string) Cond { return Cond{column: column, op: opEq, values: []string{value}} }

// In is column IN (values).
func In(column string, values ...string) Cond { return Cond{column: column, op: opIn, values: values} }

// NotIn is column NOT IN (values).
func NotIn(column string, values ...string) Cond {
	return Cond{column: column, op: opNotIn, values: values}
}

// set adds w to the query q: where[col], where[col][$in|$notIn][i], and
// under where[$or][i] for Any.
func (w Where) set(q url.Values) {
	for _, c := range w.All {
		c.set(q, "where")
	}
	for i, c := range w.Any {
		c.set(q, "where[$or]["+strconv.Itoa(i)+"]")
	}
}

func (c Cond) set(q url.Values, prefix string) {
	key := prefix + "[" + c.column + "]"
	if c.op == opEq {
		q.Set(key, c.values[0])
		return
	}
	for i, v := range c.values {
		q.Set(key+"["+string(c.op)+"]["+strconv.Itoa(i)+"]", v)
	}
}

// Row is a record whose columns a Where reads.
type Row interface {
	// Column is the record's column name as the API's where compares it.
	Column(name string) Cell
}

// Keeps reports whether the API, filtering by w, keeps r. It follows SQL's
// three-valued logic: a comparison with NULL is unknown, NOT IN of NULL
// too, and a where keeps a row only when it is true.
func (w Where) Keeps(r Row) bool {
	all := triTrue
	for _, c := range w.All {
		all = min(all, c.eval(r))
	}
	if len(w.Any) > 0 {
		anyOf := triFalse
		for _, c := range w.Any {
			anyOf = max(anyOf, c.eval(r))
		}
		all = min(all, anyOf)
	}
	return all == triTrue
}

// tri is a truth value of SQL: false, unknown or true, ordered so that AND
// is min and OR is max.
type tri int

const (
	triFalse tri = iota
	triUnknown
	triTrue
)

func (c Cond) eval(r Row) tri {
	cell := r.Column(c.column)
	in := triFalse
	for _, v := range c.values {
		in = max(in, cell.eq(v))
	}
	if c.op == opNotIn {
		return triTrue - in
	}
	return in
}

// Cell is one column of a record as the API's where compares it: NULL, a
// value, or a value of the wrong JSON type, which equals no value.
type Cell struct {
	value string
	null  bool
	other bool
}

func (c Cell) eq(v string) tri {
	switch {
	case c.null:
		return triUnknown
	case c.other:
		return triFalse
	case c.value == v:
		return triTrue
	default:
		return triFalse
	}
}

// stringCell is a text column: NULL when absent or null.
func stringCell(o Opt[string]) Cell {
	if v, ok := o.Get(); ok {
		return Cell{value: v}
	}
	return Cell{null: !o.bad, other: o.bad}
}

// flagCell is a flag: the API leaves a false flag out, so an absent one is
// false; an explicit null is NULL.
func flagCell(o Opt[bool]) Cell {
	switch v, ok := o.Get(); {
	case ok:
		return Cell{value: strconv.FormatBool(v)}
	case o.absent():
		return Cell{value: "false"}
	default:
		return Cell{null: o.null, other: o.bad}
	}
}

// nullCell is a column the record does not hold.
var nullCell = Cell{null: true}

// Column is the message record's column name, for a Where: isComment,
// isFromMe and isFromBot are flags, type is text, and any other column is
// NULL.
func (m Message) Column(name string) Cell {
	switch name {
	case "isComment":
		return flagCell(m.IsComment)
	case "isFromMe":
		return flagCell(m.IsFromMe)
	case "isFromBot":
		return flagCell(m.IsFromBot)
	case "type":
		return stringCell(m.Type)
	}
	return nullCell
}

// Column is the contact's column name, for a Where: isMe, isGroup and
// isBroadcast are flags, and any other column is NULL.
func (c Contact) Column(name string) Cell {
	switch name {
	case "isMe":
		return flagCell(c.IsMe)
	case "isGroup":
		return flagCell(c.IsGroup)
	case "isBroadcast":
		return flagCell(c.IsBroadcast)
	}
	return nullCell
}
