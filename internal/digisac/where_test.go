package digisac_test

import (
	"encoding/json"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/digisac"
)

// Keeps evaluates a Where as the API's SQL does: a comparison with NULL is
// unknown, and a row is kept only when the where is true. A flag the API
// leaves out is false; a value of the wrong JSON type equals no value.
func TestKeepsReadsAContactsFlags(t *testing.T) {
	individual := digisac.Where{All: []digisac.Cond{
		digisac.Eq(digisac.ColumnIsMe, "false"), digisac.Eq(digisac.ColumnIsGroup, "false"), digisac.Eq(digisac.ColumnIsBroadcast, "false"),
	}}
	for body, want := range map[string]bool{
		`{"isMe":false,"isGroup":false,"isBroadcast":false}`: true,
		`{}`:                   true,
		`{"isGroup":true}`:     false,
		`{"isBroadcast":null}`: false,
		`{"isMe":"no"}`:        false,
	} {
		var c digisac.Contact
		if err := json.Unmarshal([]byte(body), &c); err != nil {
			t.Fatal(err)
		}
		if got := individual.Keeps(c); got != want {
			t.Errorf("Keeps(%s) = %v, want %v", body, got, want)
		}
	}
	if !(digisac.Where{}).Keeps(digisac.Contact{}) {
		t.Error("an empty Where keeps nothing, want all")
	}
}
