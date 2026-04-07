package task

type RecurrenceType string

const (
	RecurrenceDaily         RecurrenceType = "daily"
	RecurrenceMonthly       RecurrenceType = "monthly"
	RecurrenceSpecificDates RecurrenceType = "specific_dates"
	RecurrenceEvenOdd       RecurrenceType = "even_odd"
)

type RecurrenceRule struct {
	Type        RecurrenceType `json:"type"`
	Interval    int            `json:"interval,omitempty"`       // для daily
	DaysOfMonth []int          `json:"days_of_month,omitempty"`  // для monthly
	Dates       []string       `json:"dates,omitempty"`          // для specific_dates
	Even        *bool          `json:"even,omitempty"`           // для even/odd
}