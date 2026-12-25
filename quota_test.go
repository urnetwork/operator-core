package operator

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// QuotaRefusal's JSON, which every leg decodes (owner decision 251): case_id is there for a screen review's
// refusal alone (QD-235, QD-1014), and every other refusal's body is what it was before the field.
func TestQuotaRefusalCarriesACaseOnlyWhenSet(t *testing.T) {
	// a synthetic id in the canonical uuid form
	caseId := "0195a6b8-1c2d-7e3f-8a9b-0c1d2e3f4a5b"
	for _, c := range []struct {
		refusal QuotaRefusal
		encoded string
	}{
		{
			refusal: QuotaRefusal{LimitKey: "screen_review", CaseId: caseId},
			encoded: `{"limit_key":"screen_review","limit":0,"used":0,"retry_after_ms":0,"upgrade":false,"case_id":"` + caseId + `"}`,
		},
		{
			refusal: QuotaRefusal{LimitKey: "screen_review"},
			encoded: `{"limit_key":"screen_review","limit":0,"used":0,"retry_after_ms":0,"upgrade":false}`,
		},
		{
			refusal: QuotaRefusal{LimitKey: "evs_drops_per_day", Limit: 20, Used: 20, RetryAfterMs: 1500},
			encoded: `{"limit_key":"evs_drops_per_day","limit":20,"used":20,"retry_after_ms":1500,"upgrade":false}`,
		},
		{
			refusal: QuotaRefusal{LimitKey: "sidecar_clients", Limit: 20, Used: 20, Upgrade: true},
			encoded: `{"limit_key":"sidecar_clients","limit":20,"used":20,"retry_after_ms":0,"upgrade":true}`,
		},
	} {
		encoded, err := json.Marshal(&c.refusal)
		if err != nil {
			t.Fatal(err)
		}
		if string(encoded) != c.encoded {
			t.Errorf("%+v encodes as %s, want %s", c.refusal, encoded, c.encoded)
		}
		if set := c.refusal.CaseId != ""; strings.Contains(string(encoded), `"case_id"`) != set {
			t.Errorf("%s names a case, want %t", encoded, set)
		}
		decoded := QuotaRefusal{}
		if err := json.Unmarshal([]byte(c.encoded), &decoded); err != nil {
			t.Fatal(err)
		}
		if decoded != c.refusal {
			t.Errorf("%s decodes as %+v, want %+v", c.encoded, decoded, c.refusal)
		}
	}

	// a body from before the field, and one whose case_id is empty, decode with no case
	for _, body := range []string{
		`{"limit_key":"dns_entries","limit":5,"used":5,"retry_after_ms":0,"upgrade":true}`,
		`{"limit_key":"dns_entries","limit":5,"used":5,"retry_after_ms":0,"upgrade":true,"case_id":""}`,
	} {
		decoded := QuotaRefusal{}
		if err := json.Unmarshal([]byte(body), &decoded); err != nil {
			t.Fatal(err)
		}
		if want := (QuotaRefusal{LimitKey: "dns_entries", Limit: 5, Used: 5, Upgrade: true}); decoded != want {
			t.Errorf("%s decodes as %+v, want %+v", body, decoded, want)
		}
	}
}

// QuotaLimits' StorageHosted (§20.7): each answer is carried, false too, and one that does not say is told apart from
// false, so an older api's answer never reads as a network that keeps its own storage.
func TestQuotaLimitsStorageHostedJson(t *testing.T) {
	yes, no := true, false
	for _, c := range []struct {
		hosted *bool
		body   string
	}{
		{hosted: nil, body: `{"tier":"pro","limits":{},"enforced":false}`},
		{hosted: &yes, body: `{"tier":"pro","limits":{},"enforced":false,"storage_hosted":true}`},
		{hosted: &no, body: `{"tier":"pro","limits":{},"enforced":false,"storage_hosted":false}`},
	} {
		body, err := json.Marshal(&QuotaLimits{Tier: "pro", Limits: map[string]int64{}, StorageHosted: c.hosted})
		if err != nil || string(body) != c.body {
			t.Fatalf("%s, %v, want %s", body, err, c.body)
		}
		decoded := &QuotaLimits{}
		if err := json.Unmarshal(body, decoded); err != nil {
			t.Fatal(err)
		}
		if (decoded.StorageHosted == nil) != (c.hosted == nil) || c.hosted != nil && *decoded.StorageHosted != *c.hosted {
			t.Errorf("%s decodes as %v", body, decoded.StorageHosted)
		}
	}
}

// QuotaLimits' StorageRule (§20.7): carried as storage_rule beside storage_hosted, and left out where the plan itself
// keeps the storage hosted or the answerer does not say.
func TestQuotaLimitsStorageRuleJson(t *testing.T) {
	yes, no := true, false
	for _, c := range []struct {
		hosted *bool
		rule   string
		body   string
	}{
		{hosted: &yes, rule: "", body: `{"tier":"pro","limits":{},"enforced":false,"storage_hosted":true}`},
		{hosted: &yes, rule: QuotaStorageRuleStays, body: `{"tier":"pro","limits":{},"enforced":false,"storage_hosted":true,"storage_rule":"stays"}`},
		{hosted: &no, rule: QuotaStorageRuleLocalStore, body: `{"tier":"pro","limits":{},"enforced":false,"storage_hosted":false,"storage_rule":"local_store"}`},
	} {
		body, err := json.Marshal(&QuotaLimits{Tier: "pro", Limits: map[string]int64{}, StorageHosted: c.hosted, StorageRule: c.rule})
		if err != nil || string(body) != c.body {
			t.Fatalf("%s, %v, want %s", body, err, c.body)
		}
		decoded := &QuotaLimits{}
		if err := json.Unmarshal(body, decoded); err != nil || decoded.StorageRule != c.rule {
			t.Errorf("%s decodes as %q, %v", body, decoded.StorageRule, err)
		}
	}
}

// QuotaLimits' BilledOutsideEeaUk (DESIGN-COMPUTE.md §59.6): written only when true, so an older answerer's body reads
// as "inside or not known", and an older device's as it did.
func TestQuotaLimitsBilledOutsideEeaUkJson(t *testing.T) {
	for _, c := range []struct {
		outside bool
		body    string
	}{
		{outside: false, body: `{"tier":"pro","limits":{},"enforced":false}`},
		{outside: true, body: `{"tier":"pro","limits":{},"enforced":false,"billed_outside_eea_uk":true}`},
	} {
		body, err := json.Marshal(&QuotaLimits{Tier: "pro", Limits: map[string]int64{}, BilledOutsideEeaUk: c.outside})
		if err != nil || string(body) != c.body {
			t.Fatalf("%s, %v, want %s", body, err, c.body)
		}
		decoded := &QuotaLimits{}
		if err := json.Unmarshal(body, decoded); err != nil || decoded.BilledOutsideEeaUk != c.outside {
			t.Errorf("%s decodes as %t, %v", body, decoded.BilledOutsideEeaUk, err)
		}
	}
}

// QuotaLimits' StorageMoveOpen: written only when true, so an older answerer's body reads as closed.
func TestQuotaLimitsStorageMoveOpenJson(t *testing.T) {
	for body, open := range map[string]bool{
		`{"tier":"pro","limits":{},"enforced":false}`:                          false,
		`{"tier":"pro","limits":{},"enforced":false,"storage_move_open":true}`: true,
	} {
		written, err := json.Marshal(&QuotaLimits{Tier: "pro", Limits: map[string]int64{}, StorageMoveOpen: open})
		if err != nil || string(written) != body {
			t.Fatalf("%s, %v, want %s", written, err, body)
		}
		decoded := &QuotaLimits{}
		if err := json.Unmarshal([]byte(body), decoded); err != nil || decoded.StorageMoveOpen != open {
			t.Errorf("%s decodes as %t, %v", body, decoded.StorageMoveOpen, err)
		}
	}
}

// QuotaLimits' grace fields (§20.7; owner decision 816): left out outside a grace, so an older body reads as it did,
// and carried as grace_kind and grace_end_time inside one; the kinds are "", lapse and chosen.
func TestQuotaLimitsGraceJson(t *testing.T) {
	outside, err := json.Marshal(&QuotaLimits{Tier: "pro", Limits: map[string]int64{}, Enforced: true})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"tier":"pro","limits":{},"enforced":true}`; string(outside) != want {
		t.Fatalf("outside a grace: %s, want %s", outside, want)
	}
	end := time.Date(2027, 3, 6, 12, 0, 0, 0, time.UTC)
	inside, err := json.Marshal(&QuotaLimits{Tier: "free", Limits: map[string]int64{}, GraceKind: QuotaGraceKindLapse, GraceEndTime: &end, StoredByteCount: 42})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"tier":"free","limits":{},"enforced":false,"grace_kind":"lapse","grace_end_time":"2027-03-06T12:00:00Z","stored_byte_count":42}`
	if string(inside) != want {
		t.Fatalf("inside a grace: %s, want %s", inside, want)
	}
	var decoded QuotaLimits
	if err := json.Unmarshal(inside, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.GraceKind != QuotaGraceKindLapse || decoded.GraceEndTime == nil || !decoded.GraceEndTime.Equal(end) || decoded.StoredByteCount != 42 {
		t.Fatalf("decoded %+v", decoded)
	}
	for kind, valid := range map[string]bool{"": true, QuotaGraceKindLapse: true, QuotaGraceKindChosen: true, "Lapse": false, "paid": false} {
		if QuotaGraceKindValid(kind) != valid {
			t.Errorf("kind %q valid %t", kind, !valid)
		}
	}
}
