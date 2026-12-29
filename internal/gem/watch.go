package gem

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// IST is the clock GeM bid deadlines are given in. A fixed zone, so the
// answer does not depend on the time-zone database of the machine.
var IST = time.FixedZone("IST", 5*3600+30*60)

// Status is where the group stands on one bid.
type Status string

var statuses = []struct {
	Code  Status
	Label string
}{
	{"watching", "Watching"},
	{"preparing", "Preparing the bid"},
	{"submitted", "Bid submitted"},
	{"evaluation", "Under evaluation"},
	{"reverse-auction", "In reverse auction"},
	{"won", "Won (order received)"},
	{"lost", "Lost"},
	{"cancelled", "Cancelled by the buyer"},
	{"not-bidding", "Decided not to bid"},
}

// Statuses lists the codes in order, for the interface.
func Statuses() []struct {
	Code  Status
	Label string
} {
	return statuses
}

func (s Status) valid() bool {
	for _, x := range statuses {
		if x.Code == s {
			return true
		}
	}
	return false
}

// Label is the status in words.
func (s Status) Label() string {
	for _, x := range statuses {
		if x.Code == s {
			return x.Label
		}
	}
	return string(s)
}

// beforeSubmission is true while the group still has to act before the deadline.
func (s Status) beforeSubmission() bool { return s == "watching" || s == "preparing" }

func (s Status) closed() bool {
	return s == "won" || s == "lost" || s == "cancelled" || s == "not-bidding"
}

// Event is one line of a bid's history. History is only ever appended to.
type Event struct {
	At   time.Time `json:"at"` // when it was recorded on this machine
	What string    `json:"what"`
}

// Bid is one GeM opportunity on the watchlist.
type Bid struct {
	ID         string    `json:"id"`
	Number     string    `json:"number"` // as GeM prints it, e.g. GEM/2026/B/1234567
	Title      string    `json:"title"`
	Buyer      string    `json:"buyer"`
	Category   string    `json:"category"`
	Quantity   string    `json:"quantity"`
	ValuePaise *int64    `json:"valuePaise"` // estimated value, if the bid states one
	Deadline   time.Time `json:"deadline"`   // bid end date and time, IST
	Status     Status    `json:"status"`
	Notes      string    `json:"notes"`
	Tender     Tender    `json:"tender"`
	History    []Event   `json:"history"`
}

// BidInput is a bid as typed.
type BidInput struct {
	ID       string `json:"id"`
	Number   string `json:"number"`
	Title    string `json:"title"`
	Buyer    string `json:"buyer"`
	Category string `json:"category"`
	Quantity string `json:"quantity"`
	Value    string `json:"value"`
	Deadline string `json:"deadline"` // "2027-01-15T15:00" in IST
	Status   string `json:"status"`
	Notes    string `json:"notes"`

	BuyerType        string `json:"buyerType"`
	WorksContract    string `json:"worksContract"`
	ItemInUdyamNIC   string `json:"itemInUdyamNIC"`
	JointBid         string `json:"jointBid"`
	BidMSEPreference string `json:"bidMSEPreference"`
	OwnPrice         string `json:"ownPrice"`
	L1Price          string `json:"l1Price"`
	L1IsMSE          string `json:"l1IsMSE"`
	Divisible        string `json:"divisible"`
}

// ParseDeadline reads a date and time typed in IST. A date with no time is
// refused: GeM deadlines carry a time, and guessing midnight or end of day
// would be wrong by most of a day either way.
func ParseDeadline(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	for _, layout := range []string{"2006-01-02T15:04", "2006-01-02T15:04:05", "2006-01-02 15:04"} {
		if t, err := time.ParseInLocation(layout, s, IST); err == nil {
			if t.Year() < 2000 || t.Year() > 2100 {
				return time.Time{}, fmt.Errorf("%q is not a plausible deadline", s)
			}
			return t, nil
		}
	}
	if _, err := time.Parse("2006-01-02", s); err == nil {
		return time.Time{}, fmt.Errorf("%q has no time: give the bid end time as GeM prints it (for example 15:00)", s)
	}
	return time.Time{}, fmt.Errorf("%q is not a date and time", s)
}

// ParseBid checks every typed field.
func ParseBid(in BidInput) (Bid, error) {
	b := Bid{ID: in.ID, Number: strings.TrimSpace(in.Number), Title: strings.TrimSpace(in.Title),
		Buyer: strings.TrimSpace(in.Buyer), Category: strings.TrimSpace(in.Category),
		Quantity: strings.TrimSpace(in.Quantity), Notes: strings.TrimSpace(in.Notes), Status: Status(strings.TrimSpace(in.Status))}
	if Key(b.Number) == "" {
		return b, fmt.Errorf("give the bid number as GeM prints it")
	}
	for _, f := range []string{b.Number, b.Title, b.Buyer, b.Category, b.Quantity} {
		if len(f) > 300 {
			return b, fmt.Errorf("a field is too long")
		}
	}
	if len(b.Notes) > 4000 {
		return b, fmt.Errorf("the notes are too long")
	}
	if b.Status == "" {
		b.Status = "watching"
	}
	if !b.Status.valid() {
		return b, fmt.Errorf("%q is not a bid status", in.Status)
	}
	var err error
	if b.Deadline, err = ParseDeadline(in.Deadline); err != nil {
		return b, fmt.Errorf("bid end: %w", err)
	}
	if b.ValuePaise, err = optRupees(in.Value, "estimated value"); err != nil {
		return b, err
	}
	t := Tender{BuyerType: strings.TrimSpace(in.BuyerType)}
	if _, ok := buyerTypes[t.BuyerType]; t.BuyerType != "" && !ok {
		return b, fmt.Errorf("%q is not a buyer type", in.BuyerType)
	}
	answers := []struct {
		dst  *Answer
		src  string
		what string
	}{
		{&t.WorksContract, in.WorksContract, "works contract"},
		{&t.ItemInUdyamNIC, in.ItemInUdyamNIC, "item in your Udyam NIC codes"},
		{&t.JointBid, in.JointBid, "joint bid"},
		{&t.BidMSEPreference, in.BidMSEPreference, "bid offers MSE preference"},
		{&t.L1IsMSE, in.L1IsMSE, "L1 is an MSE"},
		{&t.Divisible, in.Divisible, "quantity can be split"},
	}
	for _, a := range answers {
		if *a.dst, err = parseAnswer(a.src, a.what); err != nil {
			return b, err
		}
	}
	if t.OwnPricePaise, err = optRupees(in.OwnPrice, "your quoted price"); err != nil {
		return b, err
	}
	if t.L1PricePaise, err = optRupees(in.L1Price, "L1 price"); err != nil {
		return b, err
	}
	b.Tender = t
	return b, nil
}

// Urgency is how a bid reads on the board.
type Urgency string

const (
	Missed     Urgency = "missed"   // deadline passed with no bid recorded as submitted
	DueSoon    Urgency = "due-soon" // still to submit, deadline close
	Open       Urgency = "open"     // still to submit, time left
	Submitted  Urgency = "submitted"
	ClosedBid  Urgency = "closed"
	PastNoNews Urgency = "no-result" // submitted, deadline long past, no result recorded
)

// BoardRow is one bid as it stands at a moment.
type BoardRow struct {
	Bid           Bid     `json:"bid"`
	Urgency       Urgency `json:"urgency"`
	Left          string  `json:"left"` // "2 days 4 hours left" or "closed 3 days ago"
	StatusLabel   string  `json:"statusLabel"`
	DeadlineText  string  `json:"deadlineText"`
	Charge        *Charge `json:"charge"`
	CategoryMatch string  `json:"categoryMatch"` // the catalog category this bid's category matches
	ReadyListings int     `json:"readyListings"`
	TReDS         string  `json:"treds"`
}

func span(d time.Duration) string {
	if d < 0 {
		d = -d
	}
	days := int(d / (24 * time.Hour))
	hours := int((d % (24 * time.Hour)) / time.Hour)
	mins := int((d % time.Hour) / time.Minute)
	plural := func(n int, w string) string {
		if n == 1 {
			return fmt.Sprintf("1 %s", w)
		}
		return fmt.Sprintf("%d %ss", n, w)
	}
	switch {
	case days > 0:
		return plural(days, "day") + " " + plural(hours, "hour")
	case hours > 0:
		return plural(hours, "hour") + " " + plural(mins, "minute")
	}
	return plural(mins, "minute")
}

// Row works out how one bid stands at now. now is passed in, taken fresh
// on each request, so a page left open overnight does not judge by yesterday.
func Row(b Bid, now time.Time, p Params) BoardRow {
	r := BoardRow{Bid: b, StatusLabel: b.Status.Label(), DeadlineText: b.Deadline.In(IST).Format("Mon 2 Jan 2006, 15:04") + " IST"}
	left := b.Deadline.Sub(now)
	passed := !now.Before(b.Deadline) // at the deadline minute itself the bid is closed
	switch {
	case b.Status.closed():
		r.Urgency = ClosedBid
	case b.Status.beforeSubmission() && passed:
		r.Urgency = Missed
	case b.Status.beforeSubmission() && left <= time.Duration(p.DueSoonHours)*time.Hour:
		r.Urgency = DueSoon
	case b.Status.beforeSubmission():
		r.Urgency = Open
	case passed && now.Sub(b.Deadline) > 30*24*time.Hour:
		r.Urgency = PastNoNews
	default:
		r.Urgency = Submitted
	}
	if passed {
		r.Left = "bid closed " + span(left) + " ago"
	} else {
		r.Left = span(left) + " left"
	}
	if b.ValuePaise != nil {
		c := GeMCharge(*b.ValuePaise, p)
		r.Charge = &c
	}
	if b.Tender.BuyerType == "cpse" {
		r.TReDS, _ = ruleSays("treds-cpse")
	} else if b.Tender.BuyerType != "" {
		r.TReDS, _ = ruleSays("treds-other")
	}
	return r
}

func ruleSays(id string) (string, bool) {
	r, ok := RuleByID(id)
	return r.Says, ok
}

var urgencyOrder = map[Urgency]int{Missed: 0, DueSoon: 1, Open: 2, Submitted: 3, PastNoNews: 4, ClosedBid: 5}

// Board lists every bid, those that need action first, each group by deadline.
func Board(bids []Bid, now time.Time, p Params) []BoardRow {
	rows := make([]BoardRow, 0, len(bids))
	for _, b := range bids {
		rows = append(rows, Row(b, now, p))
	}
	sort.SliceStable(rows, func(i, j int) bool {
		oi, oj := urgencyOrder[rows[i].Urgency], urgencyOrder[rows[j].Urgency]
		if oi != oj {
			return oi < oj
		}
		return rows[i].Bid.Deadline.Before(rows[j].Bid.Deadline)
	})
	return rows
}

// Counts summarises the board for the strip at the top.
type Counts struct {
	Missed    int `json:"missed"`
	DueSoon   int `json:"dueSoon"`
	Open      int `json:"open"`
	Submitted int `json:"submitted"`
	Closed    int `json:"closed"`
}

// Summarise counts the rows by urgency.
func Summarise(rows []BoardRow) Counts {
	var c Counts
	for _, r := range rows {
		switch r.Urgency {
		case Missed:
			c.Missed++
		case DueSoon:
			c.DueSoon++
		case Open:
			c.Open++
		case Submitted, PastNoNews:
			c.Submitted++
		case ClosedBid:
			c.Closed++
		}
	}
	return c
}

// Changes describes, for the history, what an edit changed. The deadline and
// the status are the two a reviewer will ask about later.
func Changes(old, updated Bid) []string {
	out := []string{}
	if !old.Deadline.Equal(updated.Deadline) {
		out = append(out, fmt.Sprintf("bid end moved from %s to %s IST",
			old.Deadline.In(IST).Format("2 Jan 2006 15:04"), updated.Deadline.In(IST).Format("2 Jan 2006 15:04")))
	}
	if old.Status != updated.Status {
		out = append(out, fmt.Sprintf("status changed from %s to %s", old.Status.Label(), updated.Status.Label()))
	}
	return out
}
