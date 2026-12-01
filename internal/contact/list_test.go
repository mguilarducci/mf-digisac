package contact_test

import (
	"context"
	"errors"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mguilarducci/mf-digisac/internal/contact"
	"github.com/mguilarducci/mf-digisac/internal/digisac"
	"github.com/mguilarducci/mf-digisac/internal/paging"
	"github.com/mguilarducci/mf-digisac/internal/schema"
	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

const contactsPath = "/api/v1/contacts"

// contactsPage is a page of the API's contact list holding ids.
func contactsPage(lastPage string, ids ...string) string {
	items := make([]string, len(ids))
	for i, id := range ids {
		items[i] = `{"id":"` + id + `","name":"` + id + `","isMe":false,"isGroup":false,"isBroadcast":false,"serviceId":"s1","service":{"id":"s1","name":"Support"}}`
	}
	return `{"data":[` + strings.Join(items, ",") + `],"total":99,"limit":15,"currentPage":1,"lastPage":` + lastPage + `}`
}

func list(t *testing.T, pages map[string]string, p contact.ListParams) (paging.Page[contact.Contact], []url.Values, error) {
	t.Helper()
	svc, srv := newService(t, testutil.Routes{contactsPath: pages})
	page, err := resolveAndList(svc, p)
	return page, srv.RequestedQueries(contactsPath), err
}

// resolveAndList is what contacts list does: resolve p, then list it.
func resolveAndList(svc contact.Service, p contact.ListParams) (paging.Page[contact.Contact], error) {
	q, err := p.Resolve()
	if err != nil {
		return paging.Page[contact.Contact]{}, err
	}
	return svc.List(context.Background(), q)
}

func ids(cs []contact.Contact) []string {
	out := []string{}
	for _, c := range cs {
		out = append(out, c.ID)
	}
	return out
}

func TestListReturnsTheContactModelsOfThe1stPage(t *testing.T) {
	page, _, err := list(t, map[string]string{"1": contactsPage("2", "c1", "c2")}, contact.ListParams{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	want := contact.Contact{
		ID: "c1", Name: testutil.Ptr("c1"), Type: testutil.Ptr(contact.TypeIndividual),
		Service: &schema.Ref{ID: "s1", Name: testutil.Ptr("Support")}, Tags: []contact.Tag{}, CustomFields: []contact.CustomField{},
	}
	if !reflect.DeepEqual(page.Items[0], want) {
		t.Errorf("first item =\n%s\nwant\n%s", testutil.Dump(page.Items[0]), testutil.Dump(want))
	}
	if got := ids(page.Items); !reflect.DeepEqual(got, []string{"c1", "c2"}) {
		t.Errorf("ids = %v", got)
	}
	if page.Since != nil || page.Until != nil {
		t.Errorf("window = %v, %v; want nil, nil", page.Since, page.Until)
	}
}

func TestListAsksForTheServiceAndTicketInCreationOrder(t *testing.T) {
	_, queries, err := list(t, map[string]string{"1": contactsPage("1")}, contact.ListParams{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	want := url.Values{
		"page": {"1"}, "perPage": {"15"},
		"include[0]": {"service"}, "include[1]": {"currentTicket"},
		"order[0][0]": {"createdAt"}, "order[0][1]": {"ASC"},
	}
	if len(queries) != 1 || !reflect.DeepEqual(queries[0], want) {
		t.Errorf("queries = %v, want [%v]", queries, want)
	}
}

func TestListSendsTheCoercedLimitAsThePageSize(t *testing.T) {
	_, queries, err := list(t, map[string]string{"1": contactsPage("1")}, contact.ListParams{Limit: 80})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if got := queries[0].Get("perPage"); got != "50" {
		t.Errorf("perPage = %s, want 50", got)
	}
}

func TestListRejectsANegativeLimit(t *testing.T) {
	_, queries, err := list(t, map[string]string{"1": contactsPage("1")}, contact.ListParams{Limit: -1})
	if !errors.Is(err, paging.ErrInvalidLimit) {
		t.Errorf("error = %v, want ErrInvalidLimit", err)
	}
	if len(queries) != 0 {
		t.Errorf("the API was called: %v", queries)
	}
}

func TestListFiltersInTheAPIQuery(t *testing.T) {
	search := url.Values{
		"where[$or][0][name][$iLike]":            {"%ana%"},
		"where[$or][1][internalName][$iLike]":    {"%ana%"},
		"where[$or][2][alternativeName][$iLike]": {"%ana%"},
		"where[$or][3][data.number][$iLike]":     {"%ana%"},
		"where[$or][4][data.email][$iLike]":      {"%ana%"},
		"where[$or][5][idFromService][$iLike]":   {"%ana%"},
	}
	for name, tc := range map[string]struct {
		params contact.ListParams
		where  url.Values
	}{
		"service":         {contact.ListParams{Service: "s1"}, url.Values{"where[serviceId]": {"s1"}}},
		"search":          {contact.ListParams{Search: "ana"}, search},
		"type individual": {contact.ListParams{Type: contact.TypeIndividual}, url.Values{"where[isMe]": {"false"}, "where[isGroup]": {"false"}, "where[isBroadcast]": {"false"}}},
		"type group":      {contact.ListParams{Type: contact.TypeGroup}, url.Values{"where[isMe]": {"false"}, "where[isGroup]": {"true"}}},
		"type broadcast":  {contact.ListParams{Type: contact.TypeBroadcast}, url.Values{"where[isMe]": {"false"}, "where[isGroup]": {"false"}, "where[isBroadcast]": {"true"}}},
		"type self":       {contact.ListParams{Type: contact.TypeSelf}, url.Values{"where[isMe]": {"true"}}},
	} {
		t.Run(name, func(t *testing.T) {
			_, queries, err := list(t, map[string]string{"1": contactsPage("1")}, tc.params)
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			got := url.Values{}
			for k, v := range queries[0] {
				if len(k) > 6 && k[:6] == "where[" {
					got[k] = v
				}
			}
			if !reflect.DeepEqual(got, tc.where) {
				t.Errorf("where = %v, want %v", got, tc.where)
			}
		})
	}
}

func TestListResumesAtThePageItsTokenNames(t *testing.T) {
	pages := map[string]string{"1": contactsPage("2", "c1"), "2": contactsPage("2", "c2")}
	params := contact.ListParams{Limit: 1, Type: contact.TypeGroup, Service: "s1", Search: "ana"}
	svc, srv := newService(t, testutil.Routes{contactsPath: pages})
	first, err := resolveAndList(svc, params)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if first.Next == "" {
		t.Fatal("first page has no next token")
	}
	params.PageToken = first.Next
	second, err := resolveAndList(svc, params)
	if err != nil {
		t.Fatalf("List page 2: %v", err)
	}
	if got := ids(second.Items); !reflect.DeepEqual(got, []string{"c2"}) {
		t.Errorf("page 2 ids = %v, want [c2]", got)
	}
	if second.Next != "" {
		t.Errorf("last page Next = %q, want empty", second.Next)
	}
	queries := srv.RequestedQueries(contactsPath)
	if got := testutil.PageNumbers(queries); !reflect.DeepEqual(got, []string{"1", "2"}) {
		t.Errorf("pages = %v, want [1 2]", got)
	}
	if !reflect.DeepEqual(queries[0]["where[serviceId]"], queries[1]["where[serviceId]"]) || queries[1].Get("perPage") != "1" {
		t.Errorf("page 2 query %v differs from page 1 %v", queries[1], queries[0])
	}
}

func TestListRejectsATokenOfAnotherQuery(t *testing.T) {
	svc, srv := newService(t, testutil.Routes{contactsPath: {"1": contactsPage("2", "c1")}})
	first, err := resolveAndList(svc, contact.ListParams{Type: contact.TypeGroup})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for name, p := range map[string]contact.ListParams{
		"another type":  {Type: contact.TypeSelf},
		"no type":       {},
		"a service":     {Type: contact.TypeGroup, Service: "s1"},
		"a search":      {Type: contact.TypeGroup, Search: "ana"},
		"another limit": {Type: contact.TypeGroup, Limit: 20},
	} {
		p.PageToken = first.Next
		if _, err := p.Resolve(); !errors.Is(err, paging.ErrTokenMismatch) {
			t.Errorf("%s: error = %v, want ErrTokenMismatch", name, err)
		}
	}
	if n := len(srv.RequestedQueries(contactsPath)); n != 1 {
		t.Errorf("the API was called %d times, want 1", n)
	}
}

func TestListRejectsAMalformedToken(t *testing.T) {
	_, _, err := list(t, map[string]string{"1": contactsPage("1")}, contact.ListParams{PageToken: "garbage!"})
	if !errors.Is(err, paging.ErrInvalidToken) {
		t.Errorf("error = %v, want ErrInvalidToken", err)
	}
}

func TestListOfNoContactsIsAnEmptyLastPage(t *testing.T) {
	page, _, err := list(t, map[string]string{"1": `{"data":[],"total":0,"lastPage":1}`}, contact.ListParams{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if page.Items == nil || len(page.Items) != 0 || page.Next != "" {
		t.Errorf("page = %+v, want no items and no next token", page)
	}
}

// Without lastPage, a full page may have a next one and a short page is the
// last.
func TestListWithoutALastPageTellsTheEndByAShortPage(t *testing.T) {
	full, _, err := list(t, map[string]string{"1": `{"data":[{"id":"c1"}]}`}, contact.ListParams{Limit: 1})
	if err != nil || full.Next == "" {
		t.Errorf("full page: Next = %q, err = %v; want a token", full.Next, err)
	}
	short, _, err := list(t, map[string]string{"1": `{"data":[{"id":"c1"}]}`}, contact.ListParams{Limit: 2})
	if err != nil || short.Next != "" {
		t.Errorf("short page: Next = %q, err = %v; want none", short.Next, err)
	}
}

func TestListOfAContactWithoutAnIDIsAnUnexpectedResponse(t *testing.T) {
	_, _, err := list(t, map[string]string{"1": `{"data":[{"id":"c1"},{"name":"x"}],"lastPage":1}`}, contact.ListParams{})
	if !errors.Is(err, digisac.ErrUnexpectedResponse) {
		t.Errorf("error = %v, want ErrUnexpectedResponse", err)
	}
}

func TestListPassesTheClientSentinelsThrough(t *testing.T) {
	_, _, err := list(t, map[string]string{}, contact.ListParams{})
	if !errors.Is(err, digisac.ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// contacts list prints the type by the same rule as get: an absent flag is
// false.
func TestListReadsAnAbsentTypeFlagAsFalse(t *testing.T) {
	page, _, err := list(t, map[string]string{"1": `{"data":[{"id":"c1"},{"id":"c2","isGroup":true},{"id":"c3","isBroadcast":null}],"lastPage":1}`}, contact.ListParams{})
	if err != nil || len(page.Items) != 3 {
		t.Fatalf("List = %v, %v; want three Contacts", page.Items, err)
	}
	if got := page.Items[0].Type; got == nil || *got != contact.TypeIndividual {
		t.Errorf("no flags: type = %v, want individual", got)
	}
	if got := page.Items[1].Type; got == nil || *got != contact.TypeGroup {
		t.Errorf("isGroup true: type = %v, want group", got)
	}
	if got := page.Items[2].Type; got != nil {
		t.Errorf("isBroadcast null: type = %q, want null", *got)
	}
}

// A page token of an Activity list holds its noun, scope and window, so
// contacts list never resumes it.
func TestListRejectsAPageTokenOfAnActivityList(t *testing.T) {
	activity := paging.Token{Page: 2, Query: paging.Query{PerPage: 15, Filters: map[string]string{
		"list": "comments", "contact": "c1", "since": "24h", "until": "",
	}}}
	_, err := contact.ListParams{PageToken: activity.String()}.Resolve()
	if !errors.Is(err, paging.ErrTokenMismatch) {
		t.Errorf("Resolve = %v, want ErrTokenMismatch", err)
	}
}

// contacts list has no Time window: a token that carries bounds, even with
// this list's filters, would make the envelope report a window it never
// sent.
func TestListRejectsAPageTokenWithATimeWindow(t *testing.T) {
	since := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	for name, q := range map[string]paging.Query{
		"since": {PerPage: 15, Since: &since, Filters: map[string]string{}},
		"until": {PerPage: 15, Until: &since, Filters: map[string]string{}},
	} {
		_, err := contact.ListParams{PageToken: paging.Token{Page: 2, Query: q}.String()}.Resolve()
		if !errors.Is(err, paging.ErrTokenMismatch) {
			t.Errorf("%s: Resolve = %v, want ErrTokenMismatch", name, err)
		}
	}
}
