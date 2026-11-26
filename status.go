package relay

import (
	"encoding/json"
	"fmt"
)

// Status is the lifecycle state of a Job.
type Status int

const (
	Pending Status = iota
	Running
	Succeeded
	Failed
	Dead
)

var statusNames = [...]string{
	Pending:   "pending",
	Running:   "running",
	Succeeded: "succeeded",
	Failed:    "failed",
	Dead:      "dead",
}

// String returns the lowercase name of the status, or "Status(n)" if unknown.
func (s Status) String() string {
	if s < 0 || int(s) >= len(statusNames) {
		return fmt.Sprintf("Status(%d)", int(s))
	}
	return statusNames[s]
}

// MarshalJSON encodes the status as a JSON string. Unknown values are an error.
func (s Status) MarshalJSON() ([]byte, error) {
	if s < 0 || int(s) >= len(statusNames) {
		return nil, fmt.Errorf("relay: cannot marshal invalid status %d", int(s))
	}
	return json.Marshal(statusNames[s])
}

// UnmarshalJSON decodes a JSON string into a Status. Unknown names are an error.
func (s *Status) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return fmt.Errorf("relay: status must be a JSON string: %w", err)
	}
	for i, n := range statusNames {
		if n == name {
			*s = Status(i)
			return nil
		}
	}
	return fmt.Errorf("relay: unknown status %q", name)
}
