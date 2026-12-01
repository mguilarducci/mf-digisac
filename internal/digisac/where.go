package digisac

import (
	"net/url"
	"strconv"
)

// Where is the filter a list route sends as the API's where (Sequelize on
// Postgres): every condition of All and, when Any has some, at least one of
// Any. The client only encodes it into the query; the API evaluates it. A
// column holds at most one condition of each operator in All.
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

// In is column IN (values).
func In(column Column, values ...string) Cond {
	return Cond{column: column, op: opIn, values: values}
}

// NotIn is column NOT IN (values).
func NotIn(column Column, values ...string) Cond {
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
	key := prefix + "[" + c.column.name + "]"
	if c.op == opEq {
		q.Set(key, c.values[0])
		return
	}
	for i, v := range c.values {
		q.Set(key+"["+string(c.op)+"]["+strconv.Itoa(i)+"]", v)
	}
}
