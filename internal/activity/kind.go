package activity

import (
	"github.com/mguilarducci/mf-digisac/internal/digisac"
)

// typeComment is the record type of a Comment. A Comment may also come as
// another type with isComment true.
const typeComment = "comment"

// The classification of a record, declared once per noun as the API's
// where: each list sends its Where so pages stay full, and a record read
// alone is of the noun whose Where keeps it, so get and list never
// disagree. As in SQL, a NULL type or isComment is kept by no comparison
// (an absent flag is false), so such a record is of no noun.
var (
	// commentRecords are the Comments: marked isComment or of type comment.
	commentRecords = digisac.Where{
		Any: []digisac.Cond{digisac.Eq(digisac.ColumnIsComment, "true"), digisac.Eq(digisac.ColumnType, typeComment)},
	}
)
