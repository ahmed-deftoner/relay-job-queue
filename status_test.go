package relay

import (
	"encoding/json"
	"testing"
)

func TestStatusString(t *testing.T) {
	want := map[Status]string{
		Pending: "pending", Running: "running", Succeeded: "succeeded",
		Failed: "failed", Dead: "dead", Status(42): "Status(42)",
	}
	for s, w := range want {
		if got := s.String(); got != w {
			t.Errorf("Status(%d).String() = %q, want %q", int(s), got, w)
		}
	}
}

func TestStatusJSONRoundTrip(t *testing.T) {
	for _, s := range []Status{Pending, Running, Succeeded, Failed, Dead} {
		b, err := json.Marshal(s)
		if err != nil {
			t.Fatalf("marshal %v: %v", s, err)
		}
		if want := `"` + s.String() + `"`; string(b) != want {
			t.Errorf("marshal %v = %s, want %s", s, b, want)
		}
		var got Status
		if err := json.Unmarshal(b, &got); err != nil {
			t.Fatalf("unmarshal %s: %v", b, err)
		}
		if got != s {
			t.Errorf("round trip = %v, want %v", got, s)
		}
	}
}

func TestStatusJSONErrors(t *testing.T) {
	var s Status
	for _, in := range []string{`"bogus"`, `3`, `null1`} {
		if err := json.Unmarshal([]byte(in), &s); err == nil {
			t.Errorf("unmarshal %s: expected error", in)
		}
	}
	if _, err := json.Marshal(Status(99)); err == nil {
		t.Error("marshal invalid status: expected error")
	}
}

func TestJobStatusInStruct(t *testing.T) {
	var j Job
	if err := json.Unmarshal([]byte(`{"status":"dead"}`), &j); err != nil {
		t.Fatal(err)
	}
	if j.Status != Dead {
		t.Errorf("Status = %v, want Dead", j.Status)
	}
}
