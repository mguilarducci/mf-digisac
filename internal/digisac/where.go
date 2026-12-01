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

// Column is a column of a record the API's where can compare. Only the
// variables below are columns, so a table can't name one the records don't
// have: a misspelt column does not compile.
type Column struct{ name string }

// The columns of a message record.
var (
	ColumnIsComment = Column{"isComment"}
	ColumnIsFromMe  = Column{"isFromMe"}
	ColumnIsFromBot = Column{"isFromBot"}
	ColumnType      = Column{"type"}
)

// The columns of a contact.
var (
	ColumnIsMe        = Column{"isMe"}
	ColumnIsGroup     = Column{"isGroup"}
	ColumnIsBroadcast = Column{"isBroadcast"}
)

// Cond is one condition of a Where on one column. Eq, In and NotIn make
// one.
type Cond struct {
	column Column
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
func Eq(column Column, value string) Cond {
	return Cond{column: column, op: opEq, values: []string{value}}
}

// In is column IN (values). It panics on no values.
func In(column Column, values ...string) Cond { return listCond(column, opIn, values) }

// NotIn is column NOT IN (values). It panics on no values.
func NotIn(column Column, values ...string) Cond { return listCond(column, opNotIn, values) }

// listCond refuses an empty list: it would send no key, so the API would
// keep every row while Keeps kept none.
func listCond(column Column, o op, values []string) Cond {
	if len(values) == 0 {
		panic("digisac: " + string(o) + " on " + column.name + " with no values")
	}
	return Cond{column: column, op: o, values: values}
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
	key := prefix + "[" + c.column.name + "]"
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
	// Column is the record's column c as the API's where compares it.
	Column(c Column) Cell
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

// nullCell is a column the record does not hold: another record's.
var nullCell = Cell{null: true}

// Column is the message record's column c, for a Where: isComment,
// isFromMe and isFromBot are flags, type is a record type, and a contact's
// column is NULL.
func (m Message) Column(c Column) Cell {
	switch c {
	case ColumnIsComment:
		return flagCell(m.IsComment)
	case ColumnIsFromMe:
		return flagCell(m.IsFromMe)
	case ColumnIsFromBot:
		return flagCell(m.IsFromBot)
	case ColumnType:
		return typeCell(m.Type)
	}
	return nullCell
}

// typeCell is a record type. Every record has one, so a type the answer
// leaves out is read, like an absent flag, as a value: the empty type, which
// no noun names, so a Comment by its mark stays a Comment. Only an explicit
// null is NULL, which no comparison keeps, as in the API's SQL.
func typeCell(o Opt[string]) Cell {
	if o.absent() {
		return Cell{value: ""}
	}
	return stringCell(o)
}

// Column is the contact's column col, for a Where: isMe, isGroup and
// isBroadcast are flags, and a message record's column is NULL.
func (c Contact) Column(col Column) Cell {
	switch col {
	case ColumnIsMe:
		return flagCell(c.IsMe)
	case ColumnIsGroup:
		return flagCell(c.IsGroup)
	case ColumnIsBroadcast:
		return flagCell(c.IsBroadcast)
	}
	return nullCell
}
