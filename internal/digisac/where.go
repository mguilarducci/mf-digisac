package digisac

import (
	"net/url"
	"strconv"
)

// Where is the filter of a list route, as the API's where (Sequelize on
// Postgres) reads it: every condition of All holds. The domain declares one
// Where per kind of record and both sends it with a list and checks a
// record read alone with Keeps, so the two never disagree. A column holds
// at most one condition in All.
type Where struct {
	All []Cond
}

// Column is a column of a record the API's where can compare. Only the
// variables below are columns, so a table can't name one the records don't
// have: a misspelt column does not compile.
type Column struct{ name string }

// The columns of a contact.
var (
	ColumnIsMe        = Column{"isMe"}
	ColumnIsGroup     = Column{"isGroup"}
	ColumnIsBroadcast = Column{"isBroadcast"}
)

// Cond is one condition of a Where on one column. Eq makes one.
type Cond struct {
	column Column
	value  string
}

// Eq is column = value.
func Eq(column Column, value string) Cond {
	return Cond{column: column, value: value}
}

// set adds w to the query q: where[col] for each condition.
func (w Where) set(q url.Values) {
	for _, c := range w.All {
		q.Set("where["+c.column.name+"]", c.value)
	}
}

// Row is a record whose columns a Where reads.
type Row interface {
	// Column is the record's column c as the API's where compares it.
	Column(c Column) Cell
}

// Keeps reports whether the API, filtering by w, keeps r. It follows SQL's
// three-valued logic: a comparison with NULL is unknown, and a where keeps
// a row only when it is true.
func (w Where) Keeps(r Row) bool {
	all := triTrue
	for _, c := range w.All {
		all = min(all, c.eval(r))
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

func (c Cond) eval(r Row) tri { return r.Column(c.column).eq(c.value) }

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

// Column is the contact's column col, for a Where: isMe, isGroup and
// isBroadcast are flags.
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
