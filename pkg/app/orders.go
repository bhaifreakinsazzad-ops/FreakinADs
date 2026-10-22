package app

// =============================================================================
// FreakinADs — pkg/app/orders.go : Client Request Engine
// Supports both local JSON (atomic write + fsync) and cloud Supabase syncing.
// =============================================================================

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// ---------------------------------------------------------------------------
// Domain models
// ---------------------------------------------------------------------------

const (
	StNew        = "NEW"
	StQueued     = "QUEUED"
	StInProgress = "IN_PROGRESS"
	StReview     = "REVIEW"
	StDelivered  = "DELIVERED"
	StCompleted  = "COMPLETED"
	StCancelled  = "CANCELLED"
)

// StageOrder is the happy-path pipeline shown to clients as a progress tracker.
var StageOrder = []string{StNew, StQueued, StInProgress, StReview, StDelivered, StCompleted}

// StageLabels are the friendly names clients see on their tracker.
var StageLabels = map[string]string{
	StNew:        "Request Received",
	StQueued:     "In Production Queue",
	StInProgress: "Specialist Working On It",
	StReview:     "QA & Final Review",
	StDelivered:  "Delivered",
	StCompleted:  "Confirmed / Closed",
	StCancelled:  "Cancelled",
}

// SLA hours per priority — drives the countdown & overdue flags.
var SLAHours = map[string]int{"LOW": 96, "MEDIUM": 48, "HIGH": 24, "URGENT": 6}

type OrderItem struct {
	Name        string  `json:"name"`
	Qty         int     `json:"qty"`
	UnitPrice   float64 `json:"unitPrice"`
	Description string  `json:"description,omitempty"`
}

func (i OrderItem) Total() float64 { return float64(i.Qty) * i.UnitPrice }

type TimelineEvent struct {
	ID           int64          `json:"id"`
	At           time.Time      `json:"at"`
	Status       string         `json:"status"`
	Title        string         `json:"title"`
	Message      string         `json:"message"`
	Actor        string         `json:"actor"`    // "system" | "client" | "agency"
	Internal     bool           `json:"internal"` // true = only visible in Ops console
	InternalData map[string]any `json:"internalData,omitempty"`
}

type Order struct {
	ID                    string          `json:"id"`
	Ref                   string          `json:"ref"` // human ref e.g. FAD-7K3QD
	ClientName            string          `json:"clientName"`
	ClientEmail           string          `json:"clientEmail"`
	ClientCompany         string          `json:"clientCompany,omitempty"`
	LocationID            string          `json:"locationId,omitempty"` // GHL sub-account this order serves
	ServiceType           string          `json:"serviceType"`
	Priority              string          `json:"priority"` // LOW|MEDIUM|HIGH|URGENT
	Budget                float64         `json:"budget"`
	Currency              string          `json:"currency"`
	Items                 []OrderItem     `json:"items"`
	Requirements          string          `json:"requirements"`
	Attachments           []string        `json:"attachments,omitempty"` // URLs/notes of files client shared
	Status                string          `json:"status"`
	Assignee              string          `json:"assignee,omitempty"`              // which operator claimed it
	DeliverableCampaignID string          `json:"deliverableCampaignId,omitempty"` // GHL campaign linked at delivery
	DeliveryNote          string          `json:"deliveryNote,omitempty"`
	DeliveredAt           *time.Time      `json:"deliveredAt,omitempty"`
	CreatedAt             time.Time       `json:"createdAt"`
	UpdatedAt             time.Time       `json:"updatedAt"`
	SLAHours              int             `json:"slaHours"`
	Timeline              []TimelineEvent `json:"timeline"`
	RevisionCount         int             `json:"revisionCount"`
	Rating                int             `json:"rating,omitempty"` // client 1-5 after completion
	Feedback              string          `json:"feedback,omitempty"`
	PaymentMethod         string          `json:"paymentMethod,omitempty"` // "bangla_qr" | "invoice" | "wallet"
	PaymentStatus         string          `json:"paymentStatus,omitempty"` // "UNPAID" | "PENDING_VERIFICATION" | "PAID"
	TransactionID         string          `json:"transactionId,omitempty"` // TrxID from Pathao Pay / bKash / Nagad / Bank
	SenderPhone           string          `json:"senderPhone,omitempty"`   // Sender phone or account
	AmountBDT             float64         `json:"amountBdt,omitempty"`     // Amount in Bangladeshi Taka
}

// Totals ---------------------------------------------------------------

func (o *Order) Subtotal() float64 {
	var s float64
	for _, i := range o.Items {
		s += i.Total()
	}
	return s
}

func (o *Order) DueAt() time.Time { return o.CreatedAt.Add(time.Duration(o.SLAHours) * time.Hour) }

func (o *Order) IsOverdue() bool {
	if o.Status == StDelivered || o.Status == StCompleted || o.Status == StCancelled {
		return false
	}
	return time.Now().After(o.DueAt())
}

func (o *Order) ProgressPct() int {
	if o.Status == StCancelled {
		return 100
	}
	if o.Status == StCompleted {
		return 100
	}
	for idx, st := range StageOrder {
		if st == o.Status {
			return idx * 100 / (len(StageOrder) - 1)
		}
	}
	return 0
}

// PublicView strips internal-only timeline events for the client portal.
func (o *Order) PublicView() *Order {
	clone := *o
	pub := make([]TimelineEvent, 0, len(clone.Timeline))
	for _, ev := range clone.Timeline {
		if !ev.Internal {
			pub = append(pub, ev)
		}
	}
	clone.Timeline = pub
	clone.Assignee = "" // hide who's working on it — keeps the automation illusion
	return &clone
}

// ServiceCatalog is what clients can order (your resellable productized menu).
type ServiceDef struct {
	Key         string  `json:"key"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	BasePrice   float64 `json:"basePrice"`
	Unit        string  `json:"unit"` // "campaign", "report", "setup"…
	DefaultSLA  int     `json:"defaultSlaHours"`
	AutoReply   string  `json:"autoReply"` // instant confirmation message shown to client
}

func DefaultCatalog() []ServiceDef {
	return []ServiceDef{
		{Key: "google_campaign", Name: "Google Ads Campaign Build", Description: "Done-for-you search campaign: keyword research, ad copy, extensions, conversion tracking via GHL.", BasePrice: 397, Unit: "campaign", DefaultSLA: 48,
			AutoReply: "Your Google Ads build request is confirmed! Our media team has already slotted it into the production pipeline."},
		{Key: "meta_campaign", Name: "Meta (FB/IG) Campaign Build", Description: "Lead-gen or retargeting campaign on Facebook & Instagram with creatives brief and audience stack.", BasePrice: 347, Unit: "campaign", DefaultSLA: 48,
			AutoReply: "Meta campaign order received — our specialists are assigned automatically and QA begins before delivery."},
		{Key: "tiktok_campaign", Name: "TikTok Ads Campaign", Description: "Short-form video ad campaign with hook-first creative angles and Spark Ads setup.", BasePrice: 297, Unit: "campaign", DefaultSLA: 48,
			AutoReply: "TikTok ads order locked in! Expect scroll-stopping creatives within your chosen delivery window."},
		{Key: "ad_creatives", Name: "Ad Creative Pack", Description: "Set of high-converting static + video ad creatives tailored to your offer.", BasePrice: 197, Unit: "pack", DefaultSLA: 72,
			AutoReply: "Creative pack ordered — the design pipeline picked it up instantly."},
		{Key: "audit_report", Name: "Ads Audit + Strategy Report", Description: "Deep-dive audit of your ad accounts with a 90-day scaling roadmap.", BasePrice: 147, Unit: "report", DefaultSLA: 48,
			AutoReply: "Audit started. Our analysts pull your account data automatically and the report lands in your portal."},
		{Key: "ghl_tracking", Name: "GHL Tracking & Attribution Setup", Description: "Pixel, CAPI, snapshot attribution and pipeline value tracking wired end-to-end.", BasePrice: 247, Unit: "setup", DefaultSLA: 24,
			AutoReply: "Tracking setup queued — we'll wire pixels, snapshots and pipelines so every dollar is attributed."},
		{Key: "monthly_manage", Name: "Monthly Campaign Management", Description: "Ongoing optimization, bid management, negative keywords, weekly reporting.", BasePrice: 497, Unit: "month", DefaultSLA: 24,
			AutoReply: "Management plan activated. Your campaigns now have a dedicated specialist watching performance 24/7."},
		{Key: "custom", Name: "Custom Ad Request", Description: "Something else? Describe it and we'll scope, price and deliver it.", BasePrice: 0, Unit: "project", DefaultSLA: 48,
			AutoReply: "Custom request received! A strategist will review the scope immediately and keep you posted here."},
	}
}

// Catalog lookup helper
func CatalogFind(cat []ServiceDef, key string) (ServiceDef, bool) {
	for _, s := range cat {
		if s.Key == key {
			return s, true
		}
	}
	return ServiceDef{}, false
}

// ---------------------------------------------------------------------------
// Store — thread-safe JSON-file persistence
// ---------------------------------------------------------------------------

type OrderStore struct {
	mu      sync.RWMutex
	path    string
	orders  map[string]*Order
	seq     int64
	catalog []ServiceDef
	saveErr error
	sb      *SupabaseClient
}

func NewOrderStore(dir string, sb ...*SupabaseClient) (*OrderStore, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		// On read-only systems (like Vercel lambda outside /tmp), ignore error if dir is inaccessible
	}
	st := &OrderStore{path: filepath.Join(dir, "orders.json"), orders: map[string]*Order{}, catalog: DefaultCatalog()}
	if len(sb) > 0 && sb[0] != nil && sb[0].IsConfigured() {
		st.sb = sb[0]
	}

	// 1. Try loading from local disk
	data, err := os.ReadFile(st.path)
	if err == nil && len(data) > 0 {
		var dump struct {
			Seq    int64             `json:"seq"`
			Orders map[string]*Order `json:"orders"`
		}
		if json.Unmarshal(data, &dump) == nil && dump.Orders != nil {
			st.orders = dump.Orders
			st.seq = dump.Seq
		}
	}

	// 2. If Supabase is connected, load/merge remote orders
	if st.sb != nil {
		if remote, err := st.sb.LoadOrders(); err == nil && len(remote) > 0 {
			for id, ro := range remote {
				if existing, ok := st.orders[id]; !ok || ro.UpdatedAt.After(existing.UpdatedAt) {
					st.orders[id] = ro
				}
			}
		}
	}

	return st, nil
}

func (st *OrderStore) syncOrderSupabase(o *Order) {
	if st.sb != nil && st.sb.IsConfigured() && o != nil {
		go func(orderCopy Order) {
			_ = st.sb.SaveOrder(&orderCopy)
		}(*o)
	}
}

func (st *OrderStore) saveLocked() {
	st.seq++
	dump := struct {
		Seq    int64             `json:"seq"`
		Orders map[string]*Order `json:"orders"`
	}{st.seq, st.orders}
	data, err := json.MarshalIndent(dump, "", " ")
	if err != nil {
		st.saveErr = err
		return
	}
	tmp := st.path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		st.saveErr = err
		return
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		st.saveErr = err
		return
	}
	if err := f.Sync(); err != nil {
		f.Close()
		st.saveErr = err
		return
	}
	f.Close()
	st.saveErr = os.Rename(tmp, st.path)
}

func genID() string {
	const alphabet = "0123456789abcdefghijklmnopqrstuvwxyz"
	b := make([]byte, 20)
	for i := range b {
		b[i] = alphabet[rand.Intn(len(alphabet))]
	}
	return string(b)
}

func genRef() string {
	const chars = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	var sb strings.Builder
	sb.WriteString("FAD-")
	for i := 0; i < 5; i++ {
		sb.WriteByte(chars[rand.Intn(len(chars))])
	}
	return sb.String()
}

// nextEventID uses timestamp+counter uniqueness (simple & collision-safe enough).
func nextEventID(existing []TimelineEvent) int64 {
	max := time.Now().UnixMilli() << 4
	for _, e := range existing {
		if e.ID >= max {
			max = e.ID + 1
		}
	}
	return max
}

func (st *OrderStore) addEventLocked(o *Order, status, title, msg, actor string, internal bool, data map[string]any) {
	o.Timeline = append(o.Timeline, TimelineEvent{
		ID: nextEventID(o.Timeline), At: time.Now().UTC(), Status: status, Title: title,
		Message: msg, Actor: actor, Internal: internal, InternalData: data,
	})
}

// Create validates input and inserts a new order. Returns the order + the
// auto-confirmation message the client sees ("looks automatic").
func (st *OrderStore) Create(in NewOrderReq) (*Order, string, error) {
	if strings.TrimSpace(in.ClientName) == "" {
		return nil, "", fmt.Errorf("client name is required")
	}
	if strings.TrimSpace(in.ServiceType) == "" {
		return nil, "", fmt.Errorf("service type is required")
	}
	svc, ok := CatalogFind(st.Catalog(), in.ServiceType)
	if !ok {
		return nil, "", fmt.Errorf("unknown service type %q", in.ServiceType)
	}
	prio := strings.ToUpper(strings.TrimSpace(in.Priority))
	if prio == "" {
		prio = "MEDIUM"
	}
	if _, ok := SLAHours[prio]; !ok {
		return nil, "", fmt.Errorf("invalid priority")
	}
	items := in.Items
	if len(items) == 0 {
		qty := in.Quantity
		if qty <= 0 {
			qty = 1
		}
		unit := svc.BasePrice
		if svc.Key == "custom" && in.Budget > 0 {
			unit = in.Budget // custom projects priced from the stated budget
		}
		items = []OrderItem{{Name: svc.Name, Qty: qty, UnitPrice: unit, Description: in.Requirements}}
	}
	for i := range items {
		if items[i].Qty <= 0 {
			items[i].Qty = 1
		}
	}

	now := time.Now().UTC()
	payMethod := in.PaymentMethod
	if payMethod == "" {
		payMethod = "bangla_qr"
	}
	payStatus := "UNPAID"
	if strings.TrimSpace(in.TransactionID) != "" {
		payStatus = "PENDING_VERIFICATION"
	}

	o := &Order{
		ID: genID(), Ref: genRef(),
		ClientName:    strings.TrimSpace(in.ClientName),
		ClientEmail:   strings.TrimSpace(in.ClientEmail),
		ClientCompany: strings.TrimSpace(in.ClientCompany),
		LocationID:    in.LocationID,
		ServiceType:   svc.Key, Priority: prio,
		Budget: in.Budget, Currency: orDefault(in.Currency, "USD"),
		Items: items, Requirements: in.Requirements, Attachments: in.Attachments,
		Status: StNew, CreatedAt: now, UpdatedAt: now,
		SLAHours:      SLAHours[prio],
		PaymentMethod: payMethod,
		PaymentStatus: payStatus,
		TransactionID: strings.TrimSpace(in.TransactionID),
		SenderPhone:   strings.TrimSpace(in.SenderPhone),
		AmountBDT:     in.AmountBDT,
	}
	st.mu.Lock()
	st.orders[o.ID] = o
	st.addEventLocked(o, StNew, "Order placed", "Client submitted "+svc.Name+" via the portal.", "client", false, nil)
	if o.TransactionID != "" {
		st.addEventLocked(o, StNew, "Payment submitted via Bangla QR", fmt.Sprintf("Client submitted Transaction ID: %s (Sender: %s, ৳%.2f BDT). Awaiting agency verification.", o.TransactionID, o.SenderPhone, o.AmountBDT), "client", false, nil)
	}
	// Internal note: what YOU actually need to do. Hidden from client.
	st.addEventLocked(o, StNew, "Ops intake checklist", intakeChecklist(svc, o), "system", true, nil)
	st.saveLocked()
	st.syncOrderSupabase(o)
	st.mu.Unlock()
	return o, svc.AutoReply, nil
}

func intakeChecklist(svc ServiceDef, o *Order) string {
	var sb strings.Builder
	sb.WriteString("MANUAL STEPS FOR AGENCY (hidden from client): ")
	switch svc.Key {
	case "google_campaign", "meta_campaign", "tiktok_campaign":
		sb.WriteString("1) Open GHL Ads Manager for sub-account " + orDefault(o.LocationID, "(pick client)") + "; 2) Build campaign + ad groups + creatives; 3) Set budget " + fmt.Sprintf("$%.2f/day-equiv", o.Budget) + "; 4) Wire tracking; 5) Link campaign ID when delivering.")
	case "ad_creatives":
		sb.WriteString("1) Design pack per requirements; 2) Export PNG/MP4; 3) Upload to client drive; 4) Paste link in delivery note.")
	case "audit_report":
		sb.WriteString("1) Pull account metrics from dashboard; 2) Write audit doc; 3) Deliver PDF via note link.")
	case "ghl_tracking":
		sb.WriteString("1) Install pixel/CAPI in client site; 2) Create attribution snapshot in GHL; 3) Verify pipeline values flow; 4) Screenshot proof in delivery note.")
	case "monthly_manage":
		sb.WriteString("1) Add client to optimization calendar; 2) First-pass bid/negative work; 3) Schedule weekly reports.")
	default:
		sb.WriteString("1) Scope request against requirements; 2) Execute manually; 3) Deliver with note.")
	}
	return sb.String()
}

func orDefault(v, d string) string {
	if strings.TrimSpace(v) == "" {
		return d
	}
	return v
}

// List returns orders newest-first, optionally filtered by status/client/location.
func (st *OrderStore) List(filter ListFilter) []*Order {
	st.mu.RLock()
	defer st.mu.RUnlock()
	out := make([]*Order, 0, len(st.orders))
	for _, o := range st.orders {
		if filter.Status != "" && o.Status != filter.Status {
			continue
		}
		if filter.ClientEmail != "" &&
			!strings.EqualFold(o.ClientEmail, filter.ClientEmail) &&
			!strings.EqualFold(o.Ref, filter.ClientEmail) &&
			!strings.EqualFold(o.ID, filter.ClientEmail) {
			continue
		}
		if filter.LocationID != "" && o.LocationID != filter.LocationID {
			continue
		}
		if filter.Search != "" {
			hay := strings.ToLower(o.Ref + " " + o.ClientName + " " + o.ClientCompany + " " + o.ServiceType + " " + o.Requirements)
			if !strings.Contains(hay, strings.ToLower(filter.Search)) {
				continue
			}
		}
		out = append(out, o)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out
}

func (st *OrderStore) Get(id string) (*Order, bool) {
	st.mu.RLock()
	defer st.mu.RUnlock()
	o, ok := st.orders[id]
	return o, ok
}

// Advance moves an order to a new status (ops action). Validates transitions.
func (st *OrderStore) Advance(id, to, actorMsg string, data map[string]any) (*Order, error) {
	to = strings.ToUpper(to)
	st.mu.Lock()
	defer st.mu.Unlock()
	o, ok := st.orders[id]
	if !ok {
		return nil, fmt.Errorf("order not found")
	}
	if o.Status == StCompleted || o.Status == StCancelled {
		return nil, fmt.Errorf("order is closed (%s)", o.Status)
	}
	valid := false
	for _, s := range []string{StQueued, StInProgress, StReview, StDelivered, StCompleted, StCancelled} {
		if s == to {
			valid = true
		}
	}
	if !valid {
		return nil, fmt.Errorf("invalid target status %q", to)
	}
	prev := o.Status
	o.Status = to
	o.UpdatedAt = time.Now().UTC()

	label := StageLabels[to]
	// Every stage transition is a client-visible milestone (the tracker must
	// actually move). Internal-only events are the intake checklist & rework nudges.
	internal := false
	clientMsg := actorMsg
	if clientMsg == "" {
		clientMsg = defaultStageMessage(to, o)
	}
	title := label
	if to == StDelivered {
		title = "Delivered 🎉"
	}
	st.addEventLocked(o, to, title, clientMsg, "agency", internal, data)

	if to == StDelivered {
		now := time.Now().UTC()
		o.DeliveredAt = &now
	}
	if to == StInProgress && o.Assignee == "" {
		o.Assignee = "media-team"
	}
	if to == StDelivered && o.DeliverableCampaignID == "" {
		if cid, ok := data["campaignId"].(string); ok {
			o.DeliverableCampaignID = cid
		}
	}
	if to == StDelivered {
		if note, ok := data["deliveryNote"].(string); ok {
			o.DeliveryNote = note
		}
	}
	st.saveLocked()
	st.syncOrderSupabase(o)
	_ = prev
	return o, nil
}

func defaultStageMessage(to string, o *Order) string {
	switch to {
	case StQueued:
		return "Your request has been automatically routed to the next available specialist slot."
	case StInProgress:
		return "A media specialist is now actively building your request."
	case StReview:
		return "Work complete — running quality checks before delivery."
	case StDelivered:
		return "Delivered! Check the details below. Reply here if any tweaks are needed."
	case StCompleted:
		return "Order closed. Thanks for confirming — reviews welcome ⭐"
	case StCancelled:
		return "This order was cancelled."
	}
	return o.Status
}

// Cancel marks cancelled with reason (visible to client).
func (st *OrderStore) Cancel(id, reason string) (*Order, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	o, ok := st.orders[id]
	if !ok {
		return nil, fmt.Errorf("order not found")
	}
	if o.Status == StCompleted {
		return nil, fmt.Errorf("completed orders cannot be cancelled")
	}
	o.Status = StCancelled
	o.UpdatedAt = time.Now().UTC()
	if reason == "" {
		reason = "Cancelled by agency."
	}
	st.addEventLocked(o, StCancelled, "Cancelled", reason, "agency", false, nil)
	st.saveLocked()
	st.syncOrderSupabase(o)
	return o, nil
}

// ClientComment appends a client message/tweak request onto the timeline and
// bumps revision count (also nudges REWORK internally).
func (st *OrderStore) ClientComment(id, msg string) (*Order, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	o, ok := st.orders[id]
	if !ok {
		return nil, fmt.Errorf("order not found")
	}
	if strings.TrimSpace(msg) == "" {
		return nil, fmt.Errorf("empty message")
	}
	o.RevisionCount++
	o.UpdatedAt = time.Now().UTC()
	st.addEventLocked(o, o.Status, "Client update", msg, "client", false, nil)
	if o.Status == StDelivered {
		// rework loop: goes back to in-progress internally but client just sees "update received"
		o.Status = StInProgress
		st.addEventLocked(o, StInProgress, "Rework started", "Tweak request accepted — back into production.", "agency", true, nil)
	}
	st.saveLocked()
	st.syncOrderSupabase(o)
	return o, nil
}

// RateAndClose lets the client confirm satisfaction -> COMPLETED.
func (st *OrderStore) RateAndClose(id string, rating int, feedback string) (*Order, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	o, ok := st.orders[id]
	if !ok {
		return nil, fmt.Errorf("order not found")
	}
	if o.Status != StDelivered {
		return nil, fmt.Errorf("only delivered orders can be confirmed")
	}
	if rating < 1 || rating > 5 {
		rating = 5
	}
	o.Rating = rating
	o.Feedback = feedback
	o.Status = StCompleted
	o.UpdatedAt = time.Now().UTC()
	st.addEventLocked(o, StCompleted, "Confirmed ⭐", fmt.Sprintf("Client confirmed delivery (%d/5). %s", rating, feedback), "client", false, nil)
	st.saveLocked()
	st.syncOrderSupabase(o)
	return o, nil
}

// SubmitPayment allows client to submit/update their Bangla QR Transaction ID
func (st *OrderStore) SubmitPayment(id, trxID, senderPhone string, amountBDT float64) (*Order, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	o, ok := st.orders[id]
	if !ok {
		return nil, fmt.Errorf("order not found")
	}
	trxID = strings.TrimSpace(trxID)
	if trxID == "" {
		return nil, fmt.Errorf("transaction ID cannot be empty")
	}
	o.TransactionID = trxID
	o.SenderPhone = strings.TrimSpace(senderPhone)
	o.PaymentMethod = "bangla_qr"
	o.PaymentStatus = "PENDING_VERIFICATION"
	if amountBDT > 0 {
		o.AmountBDT = amountBDT
	}
	o.UpdatedAt = time.Now().UTC()
	st.addEventLocked(o, o.Status, "Payment submitted via Bangla QR", fmt.Sprintf("Client submitted Transaction ID: %s (Sender: %s, ৳%.2f BDT). Awaiting agency verification.", o.TransactionID, o.SenderPhone, o.AmountBDT), "client", false, nil)
	st.saveLocked()
	st.syncOrderSupabase(o)
	return o, nil
}

// VerifyPayment allows agency operator to confirm verified receipt of payment
func (st *OrderStore) VerifyPayment(id string) (*Order, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	o, ok := st.orders[id]
	if !ok {
		return nil, fmt.Errorf("order not found")
	}
	o.PaymentStatus = "PAID"
	o.UpdatedAt = time.Now().UTC()
	st.addEventLocked(o, o.Status, "Payment verified ✅", fmt.Sprintf("Agency confirmed receipt of payment (TrxID: %s).", o.TransactionID), "agency", false, nil)
	st.saveLocked()
	st.syncOrderSupabase(o)
	return o, nil
}

// Stats powers the ops KPI strip.
type StoreStats struct {
	Total     int            `json:"total"`
	ByStatus  map[string]int `json:"byStatus"`
	Open      int            `json:"open"`
	Overdue   int            `json:"overdue"`
	Delivered int            `json:"delivered"`
	Revenue   float64        `json:"revenue"`
	AvgRating float64        `json:"avgRating"`
}

func (st *OrderStore) Stats() StoreStats {
	st.mu.RLock()
	defer st.mu.RUnlock()
	s := StoreStats{ByStatus: map[string]int{}}
	var rated, sum int
	for _, o := range st.orders {
		s.Total++
		s.ByStatus[o.Status]++
		if o.Status != StCompleted && o.Status != StCancelled {
			s.Open++
			if o.IsOverdue() {
				s.Overdue++
			}
		}
		if o.Status == StDelivered || o.Status == StCompleted {
			s.Delivered++
			s.Revenue += o.Subtotal()
		}
		if o.Rating > 0 {
			sum += o.Rating
			rated++
		}
	}
	if rated > 0 {
		s.AvgRating = float64(sum) / float64(rated)
	}
	return s
}

func (st *OrderStore) Catalog() []ServiceDef {
	st.mu.RLock()
	defer st.mu.RUnlock()
	return st.catalog
}

// ---------------------------------------------------------------------------
// Request/response DTOs used by server handlers
// ---------------------------------------------------------------------------

type NewOrderReq struct {
	ClientName    string      `json:"clientName"`
	ClientEmail   string      `json:"clientEmail"`
	ClientCompany string      `json:"clientCompany"`
	LocationID    string      `json:"locationId"`
	ServiceType   string      `json:"serviceType"`
	Priority      string      `json:"priority"`
	Quantity      int         `json:"quantity"`
	Budget        float64     `json:"budget"`
	Currency      string      `json:"currency"`
	Requirements  string      `json:"requirements"`
	Attachments   []string    `json:"attachments"`
	Items         []OrderItem `json:"items"`
	PaymentMethod string      `json:"paymentMethod"`
	TransactionID string      `json:"transactionId"`
	SenderPhone   string      `json:"senderPhone"`
	AmountBDT     float64     `json:"amountBdt"`
}

type ListFilter struct {
	Status      string
	ClientEmail string
	LocationID  string
	Search      string
}


// SampleShowcaseOrders returns realistic client-facing showcase orders so new
// visitors can preview the 6-step production tracker, Bangla QR verification,
// and live linked campaign ROAS without submitting a form first.
func SampleShowcaseOrders() []*Order {
	now := time.Now().UTC()
	delivAt := now.Add(-4 * time.Hour)
	return []*Order{
		{
			ID:                    "demo-showcase-1",
			Ref:                   "FAD-8K92P",
			ClientName:            "Dr. Farhana Rahman",
			ClientEmail:           "sample@client.demo",
			ClientCompany:         "Apex Dental Clinics",
			LocationID:            "loc-demo-1",
			ServiceType:           "google_campaign",
			Priority:              "HIGH",
			Budget:                2400,
			Currency:              "USD",
			Items:                 []OrderItem{{Name: "Google Ads Campaign Build", Qty: 1, UnitPrice: 397}},
			Requirements:          "High-intent Google Search & PMax campaign for $99 Dental Implant Consultation + Free 3D CT Scan. Target 15km radius with call extensions and instant SMS booking.",
			Status:                StDelivered,
			DeliverableCampaignID: "cmp-1001",
			DeliveryNote:          "Your 'Emergency Dental — Search' campaign is live with 3 high-intent ad groups, 15 RSA headlines, negative keyword shield, and verified conversion tracking (13.8× ROAS).",
			DeliveredAt:           &delivAt,
			CreatedAt:             now.Add(-26 * time.Hour),
			UpdatedAt:             delivAt,
			SLAHours:              24,
			PaymentMethod:         "bangla_qr",
			PaymentStatus:         "PAID",
			TransactionID:         "PTH9847261A",
			SenderPhone:           "01755675963",
			AmountBDT:             48434,
			Timeline: []TimelineEvent{
				{ID: 1, At: now.Add(-26 * time.Hour), Status: StNew, Title: "Order placed", Message: "Submitted Google Ads Campaign Build with AI-polished brief.", Actor: "client"},
				{ID: 2, At: now.Add(-25 * time.Hour), Status: StNew, Title: "Payment verified ✅", Message: "Bangla QR / Pathao Pay payment verified via AI Receipt OCR (TrxID: PTH9847261A · ৳48,434 BDT).", Actor: "agency"},
				{ID: 3, At: now.Add(-22 * time.Hour), Status: StQueued, Title: "In Production Queue", Message: "Assigned to Senior Search Architect; keyword & competitor audit completed.", Actor: "agency"},
				{ID: 4, At: now.Add(-14 * time.Hour), Status: StInProgress, Title: "Specialist Working On It", Message: "Built 3 ad groups (High-Intent Search, PMax Local, Remarketing) and configured call/lead extensions.", Actor: "agency"},
				{ID: 5, At: now.Add(-6 * time.Hour), Status: StReview, Title: "QA & Final Review", Message: "Conversion pixel, CAPI event deduplication, and negative keyword list verified.", Actor: "agency"},
				{ID: 6, At: delivAt, Status: StDelivered, Title: "Delivered 🎉", Message: "Campaign activated and linked to your live performance dashboard!", Actor: "agency"},
			},
		},
		{
			ID:            "demo-showcase-2",
			Ref:           "FAD-3M71X",
			ClientName:    "Dr. Farhana Rahman",
			ClientEmail:   "sample@client.demo",
			ClientCompany: "Bella Medi-Spa",
			LocationID:    "loc-demo-3",
			ServiceType:   "tiktok_campaign",
			Priority:      "URGENT",
			Budget:        1500,
			Currency:      "USD",
			Items:         []OrderItem{{Name: "TikTok Ads Campaign", Qty: 1, UnitPrice: 297}},
			Requirements:  "3 scroll-stopping 15s UGC Reels/TikTok hooks for HydraFacial + 20% VIP Voucher with instant lead form.",
			Status:        StInProgress,
			CreatedAt:     now.Add(-3 * time.Hour),
			UpdatedAt:     now.Add(-45 * time.Minute),
			SLAHours:      6,
			PaymentMethod: "bangla_qr",
			PaymentStatus: "PAID",
			TransactionID: "BKS7419028X",
			SenderPhone:   "01755675963",
			AmountBDT:     36234,
			Timeline: []TimelineEvent{
				{ID: 10, At: now.Add(-3 * time.Hour), Status: StNew, Title: "Order placed", Message: "Submitted Express 6h TikTok UGC Campaign build.", Actor: "client"},
				{ID: 11, At: now.Add(-165 * time.Minute), Status: StQueued, Title: "Payment verified ✅", Message: "bKash Bangla QR payment verified (TrxID: BKS7419028X · ৳36,234 BDT).", Actor: "agency"},
				{ID: 12, At: now.Add(-45 * time.Minute), Status: StInProgress, Title: "Specialist Working On It", Message: "Generating voiceover hooks and configuring Spark Ads audience targeting stack.", Actor: "agency"},
			},
		},
	}
}
