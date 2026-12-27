// Env.Quota (§20.7), implemented by server: limits, rates, edge leases and usage. Moved from sidecar's
// host_quota.go, with QuotaRefusal and QuotaLimits from its api_quota.go, whose JSON every leg decodes
// (owner decision 251).

package operator

import (
	"context"
	"time"

	"github.com/urnetwork/connect"
)

// A refusal maps to 402 with x402 terms when a purchase lifts the limit, 429 with Retry-After when a
// window resets (server/controller/x402_controller.go:849; server/router/handler_utils.go:604-609), else
// Error{RESOURCE_EXHAUSTED} (§6.5) or stream quota.
type QuotaRefusal struct {
	LimitKey     string `json:"limit_key"`
	Limit        int64  `json:"limit"`
	Used         int64  `json:"used"`
	RetryAfterMs uint32 `json:"retry_after_ms"`
	// A purchase or a higher tier lifts it.
	Upgrade bool `json:"upgrade"`
	// For limit_key screen_review alone: the review case, in its canonical uuid form, that the refusal opened or
	// joined, so the network can name it (QD-235, QD-1014). Empty, and left out, for every other limit.
	CaseId string `json:"case_id,omitempty"`
	// When the limit ends by itself, in Unix milliseconds: the end of a network's first seven days, whose lower limits
	// no plan lifts (owner decision 1509). 0, and left out, for every limit with no such end.
	UntilMs int64 `json:"until_ms,omitempty"`
}

// A network's effective limits after its network_sidecar_limit rows (NetworkSidecarLimits, §20.5):
// Quota.Limits's result and GET /sidecar/limits's body. Producers cache it 5 s (§20.7).
type QuotaLimits struct {
	// "free" (Community), "pro" or "team" (§20.5).
	Tier string `json:"tier"`
	// By §20.4's keys, the same limit_key QuotaRefusal and network_sidecar_limit carry: its sidecar:
	// block's and its sidecar_abuse: block's, the directory_* keys among them, which §16.11's daemons and
	// readers apply (D-QUOTA-11). Bytes count as bytes, a true is 1 and a false 0, and -1 means none, as
	// `none` does in §20.4. A key absent here reads 0, which §20.5 defines as not included, so a limit this
	// build does not know fails closed.
	Limits map[string]int64 `json:"limits"`
	// enforce_sidecar_limits's state, which api sets from pro.yml's switch while Tier and Limits keep
	// reporting the plan as configured (§20.5's switch; owner decision 520). A local pre-check, a daemon's
	// or a reader's, refuses on a limit only while it is true, so its refusals ship dark as api's do; the
	// closure floor and pacing apply whatever it says, since they hold while a network is spent, which is
	// never dark. Absent reads false, so an older api's answer refuses nothing locally.
	Enforced bool `json:"enforced"`
	// A fall to Community inside its grace (§20.7; owner decision 816): QuotaGraceKindLapse or QuotaGraceKindChosen,
	// the hosted store read-only meanwhile, paying or upgrading restoring all. "" and left out outside a grace. A
	// grace whose kind the market has not given yet reads as a lapse.
	GraceKind string `json:"grace_kind,omitempty"`
	// When the hosted copies are deleted, from which an Owner's devices count the days left; nil outside a grace.
	GraceEndTime *time.Time `json:"grace_end_time,omitempty"`
	// The network's hosted stored-byte count, api-13's, which §11.12's wizard reads as the hosted room
	// (storage-plan-wizard-hosted-room, QD-1581). Never a local store's bytes.
	StoredByteCount int64 `json:"stored_byte_count,omitempty"`
	// What the network stores there without credit, in bytes: 10 GB on Pro and on a compute plan, a Team's for each paid
	// seat together, and room for the settings alone where nothing is paid (owner decision 1341). What lies above it is
	// paid from the credit. -1 is no end. Absent where nothing of the network lies there.
	StorageIncluded int64 `json:"storage_included,omitempty"`
	// Whether the network's current store and its log are hosted, a compute plan's or a Team's, or kept by the network
	// itself, Community's and Pro's without a compute plan (§20.7; DESIGN-COMPUTE.md §48.11). api answers it from
	// the plan, which Tier alone does not tell: a compute plan's network reads "pro", and "free" while its payment is
	// retried past Pro's grace. nil and left out where the answerer does not say, an api before this field: unknown,
	// never the network's own.
	StorageHosted *bool `json:"storage_hosted,omitempty"`
	// By which rule, where the plan keeps no hosted storage (§20.7): QuotaStorageRuleLocalStore or
	// QuotaStorageRuleStays. "" and left out on a compute plan and a Team, and where the answerer does not say. It is
	// for what a screen says: where the store is, StorageHosted alone decides.
	StorageRule string `json:"storage_rule,omitempty"`
	// Set while the network's storage may still be on its way here from its own devices: its log came that way.
	Move *QuotaStorageMove `json:"move,omitempty"`
	// GET /sidecar/limits alone says it: the network's payments of the last 400 days came from outside the EEA and the
	// UK, every one whose country is known, and at least one is (DESIGN-COMPUTE.md §59.6). Never which country. False
	// and left out where one came from inside, where none says, and where the answerer does not know the field: a
	// device then holds the network to the rule for the EEA and the UK.
	BilledOutsideEeaUk bool `json:"billed_outside_eea_uk,omitempty"`
	// GET /sidecar/limits alone says it: whether the network can move the storage of its own devices here now. False and
	// left out while the move is closed, and where the answerer does not know the field: no screen offers one then.
	StorageMoveOpen bool `json:"storage_move_open,omitempty"`
	// Whether the network can bring what our servers hold of it, its log among it, back to a device of its own now: its
	// plan keeps no storage with us any more. False and left out where api does not know the field.
	StorageHomeOpen bool `json:"storage_home_open,omitempty"`
	// Set while our servers hold files of a network whose plan ended and nothing pays for them (quota_plan_end.go).
	PlanEnd *QuotaPlanEnd `json:"plan_end,omitempty"`
	// GET /sidecar/limits alone says it: how many devices of the network count now against Limits' concurrent_clients,
	// the most it may have connected at once (owner decision 1515). nil and left out where the count didn't read, where
	// nothing counts, and where the answerer does not know the field: a program then refuses nothing by it.
	DevicesConnected *int64 `json:"devices_connected,omitempty"`
	// GET /sidecar/limits alone says it: when the network's first seven days end, whose lower limits (publishes, DNS
	// entries) no plan lifts. nil and left out once they are over, and where the answerer does not know the field.
	FirstDaysEndTime *time.Time `json:"first_days_end_time,omitempty"`
}

// How the storage of a network whose log came to us from its own devices goes on moving here (DESIGN.md §11.13.1's
// moves row): what a device reads before it sends the next repo, and what a page says while none goes.
type QuotaStorageMove struct {
	// Whether files are taken now: the plan that holds them here is paid, and the credit covers more than what is stored.
	Files bool `json:"files"`
	// Why not: QuotaStorageMoveWaitPayment or QuotaStorageMoveWaitCredit. "" while files are taken.
	Wait string `json:"wait"`
	// What the credit lacks for what is stored here already, in nano-USD. 0 where it lacks nothing.
	MissingNanoUsd int64 `json:"missing_nano_usd,omitempty"`
	// How many more bytes the credit covers. A repo that does not fit is not sent.
	RoomByteCount int64 `json:"room_byte_count,omitempty"`
}

// QuotaStorageMove.Wait's values: no plan that holds files here is paid, or the credit covers no more bytes.
const (
	QuotaStorageMoveWaitPayment = "payment"
	QuotaStorageMoveWaitCredit  = "credit"
)

// QuotaLimits.StorageRule's values.
const (
	// The network keeps its own storage: its log and files are on its own devices.
	QuotaStorageRuleLocalStore = "local_store"
	// Our servers already held the network's log and files when the rule came, or when its plan ended, and they stay
	// there with everything they do until the person brings them home. No screen asks to move them meanwhile.
	QuotaStorageRuleStays = "stays"
)

// §20.7's grace kinds, network_quota_state.grace_kind's values.
const (
	// A payment lapsed: 90 days, its mail deposits landing within the paid limit.
	QuotaGraceKindLapse = "lapse"
	// A chosen downgrade: 30 days, nothing new landing.
	QuotaGraceKindChosen = "chosen"
)

// Whether kind is one QuotaLimits.GraceKind may hold: "", lapse or chosen.
func QuotaGraceKindValid(kind string) bool {
	switch kind {
	case "", QuotaGraceKindLapse, QuotaGraceKindChosen:
		return true
	}
	return false
}

// A network in a downgrade's grace on the over-limit list (§20.7): evs keeps its hosted store read-only, refusing
// with Refusal, and takes a lapse's mail deposits while MailRefusal is nil.
type QuotaGrace struct {
	// QuotaGraceKindLapse or QuotaGraceKindChosen; "" while the kind is not known yet, read as a lapse.
	Kind string
	// When the hosted copies are deleted.
	EndTime time.Time
	// The refusal for anything that adds payload: {storage, 0, count, upgrade true}.
	Refusal *QuotaRefusal
	// The refusal for a mail deposit: nil for a lapse under its paid limit, which takes the deposit; the paid
	// limit's refusal past it; Refusal for a chosen downgrade.
	MailRefusal *QuotaRefusal
}

// One producer's window of usage, sent every 60 s and flushed on SIGTERM. A producer retries an
// unanswered batch for at most 10 min, then drops it, counted and alerting: under-billing, never
// double-billing (§20.6).
type UsageBatch struct {
	// The retry identity: the first 16 B of SHA-256(producerInstanceId || windowSeq), where
	// producerInstanceId is 16 random bytes drawn at process start. A drop job's batch takes the first
	// 16 B of SHA-256(scanId || cursor range) instead (§20.6).
	BatchId connect.Id
	// "evs", "tlsedge", "mxedge", "smtpedge"; "taskworker" for evacuation's staged frees and the drop
	// job's deletes and holds.
	Producer string
	// 60 s windows.
	WindowStart time.Time
	Events      []*UsageEvent
}

// One network's usage on one meter in a batch. It names no repo, host or peer: §2.8's evs-9 lists
// transfer bytes per caller network and stored-byte deltas per repo network, and no more (I-18).
type UsageEvent struct {
	// Transfer: the caller's network. A stored-byte delta: the repo's network.
	NetworkId connect.Id
	// The meter it counts on, such as "tls" (§13.6).
	Meter string
	// Bytes to debit from the network's transfer balance.
	TransferByteCount int64
	// Moves the nightly stored count between passes (§20.7); negative when content is freed.
	StoredByteDelta int64
}

// Quota.OverLimit's answer, which evs and sockets re-read every 5 s, so writes overshoot by about a minute
// (§20.6). Each map holds the refusal to answer, keyed by network.
type QuotaOverLimit struct {
	// Over their storage limit: evs refuses their payload-adding uploads and pushes (§11.13).
	StorageNetworkIdRefusals map[connect.Id]*QuotaRefusal
	// Spent, with no balance left: new streams get quota and a Find names no ticket (§9.6), and evs
	// refuses as above (§20.6).
	SpentNetworkIdRefusals map[connect.Id]*QuotaRefusal
	// In a downgrade's grace, whatever enforce_sidecar_limits says (§20.7): their hosted stores read-only.
	GraceNetworks map[connect.Id]*QuotaGrace
}

// §20.7. Producers cache limits 5 s. A zero network, debit or batch id is the caller's bug and an error,
// never a lookup: it names no one's limits or balance, and two calls sharing a zero id would read as one
// retried, the second counting nothing. Safe for concurrent use.
type Quota interface {
	// The network's effective limits.
	Limits(ctx context.Context, networkId connect.Id) (*QuotaLimits, error)
	// Counts keyAmounts against the network's rates in one all-or-none script on {sq_<network_id>}, once
	// per debitId, so a retry of a pass counts nothing twice. A non-nil refusal counted and recorded
	// nothing, so the same debitId asked again is judged afresh (DESIGN-DETAILS 13.2.1). Fails open for one
	// window if Redis is lost (§20.7).
	CountRate(ctx context.Context, networkId connect.Id, keyAmounts map[string]int64, debitId connect.Id) (*QuotaRefusal, error)
	// A lease for one edge process on one network and meter, drawing on escrow's per-balance reservations,
	// 64 MiB at a time and 16 MiB on Community (§20.6). A non-nil refusal holds no lease and marks the
	// network spent.
	Lease(ctx context.Context, networkId connect.Id, meter string) (QuotaLease, *QuotaRefusal, error)
	// Every 60 s per producer; idempotent per BatchId (§20.6).
	ReportUsage(ctx context.Context, batch *UsageBatch) error
	// evs and sockets, every 5 s: networks over their storage limit, or spent.
	OverLimit(ctx context.Context) (*QuotaOverLimit, error)
}

// One lease, safe for concurrent use. It renews itself at 75% used (§20.6).
type QuotaLease interface {
	// Atomic, with no I/O, so it runs inline on a stream. False: the lease has run out, and the network is
	// spent until a new Lease says otherwise.
	Spend(byteCount int64) bool
	// Settles and releases, returning the unused rest in reverse draw order.
	Close()
}
