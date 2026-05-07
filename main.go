package pediculia

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// AgeBand is intentionally coarse: Pediculia is not a diagnostic or prescribing tool.
type AgeBand string

const (
	AgeInfant      AgeBand = "infant"
	AgeUnderTwo    AgeBand = "under_two"
	AgeChild       AgeBand = "child"
	AgeTeen        AgeBand = "teen"
	AgeAdult       AgeBand = "adult"
	AgeUnspecified AgeBand = "unspecified"
)

// EvidenceStatus describes what was actually observed.
type EvidenceStatus string

const (
	EvidenceLiveLice  EvidenceStatus = "live_lice"
	EvidenceNitsOnly  EvidenceStatus = "nits_only"
	EvidenceUncertain EvidenceStatus = "uncertain"
	EvidenceMonitor   EvidenceStatus = "monitor_no_live_lice"
)

// DecisionLane is the conservative planning lane returned for a case.
type DecisionLane string

const (
	LaneLikelyActive     DecisionLane = "likely_active_infestation"
	LaneInspectMonitor   DecisionLane = "inspect_and_monitor"
	LaneUncertainInspect DecisionLane = "uncertain_reinspect_or_nurse"
	LaneRouteAway        DecisionLane = "route_to_clinician_pharmacist_or_school_nurse"
)

// OvicidalStatus controls timing language without inventing product instructions.
type OvicidalStatus string

const (
	OvicidalYes     OvicidalStatus = "ovicidal"
	OvicidalNo      OvicidalStatus = "non_ovicidal"
	OvicidalUnknown OvicidalStatus = "unknown"
)

// LiceCase captures a single person's lice-readiness input.
type LiceCase struct {
	PersonID            string
	AgeBand             AgeBand
	LiveLiceSeen        bool
	NitsCloseToScalp    bool
	NitsFartherOut      bool
	LooseDebrisOnly     bool
	InspectorConfidence string // low, medium, high, or free-text
	SymptomNotes        []string
	RouteAway           RouteAway
	InspectionTime      time.Time
}

// RouteAway contains boundaries that should override home planning.
type RouteAway struct {
	YoungChild                     bool
	ScalpSoresOrInfection          bool
	AllergyConcern                 bool
	EyeExposure                    bool
	TreatmentFailure               bool
	PregnancyQuestion              bool
	SchoolPolicyConflict           bool
	ProductMisuse                  bool
	RepeatedLiveLiceAfterTreatment bool
}

// Reasons returns human-readable route-away reasons.
func (r RouteAway) Reasons() []string {
	var out []string
	if r.YoungChild {
		out = append(out, "young child or product age-limit question")
	}
	if r.ScalpSoresOrInfection {
		out = append(out, "scalp sores, infection, significant irritation, or broken skin")
	}
	if r.AllergyConcern {
		out = append(out, "allergy, sensitivity, or prior reaction concern")
	}
	if r.EyeExposure {
		out = append(out, "eye exposure or urgent exposure concern")
	}
	if r.TreatmentFailure {
		out = append(out, "treatment failure or suspected resistance")
	}
	if r.PregnancyQuestion {
		out = append(out, "pregnancy/breastfeeding or caregiver medical question")
	}
	if r.SchoolPolicyConflict {
		out = append(out, "school/camp policy conflict or return-to-school dispute")
	}
	if r.ProductMisuse {
		out = append(out, "possible product misuse, repeated unlabeled dosing, or unsafe remedy")
	}
	if r.RepeatedLiveLiceAfterTreatment {
		out = append(out, "live lice after correctly timed treatment/retreatment")
	}
	return out
}

// TreatmentProduct records label-derived timing; the label remains authoritative.
type TreatmentProduct struct {
	Name                    string
	ActiveIngredient        string
	OvicidalStatus          OvicidalStatus
	LabelRetreatmentMinDays int
	LabelRetreatmentMaxDays int
	AgeLimitNote            string
	ContraindicationFlags   []string
}

// ContactRole describes exposure relationship.
type ContactRole string

const (
	RoleHousehold        ContactRole = "household"
	RoleBedSharer        ContactRole = "bed_sharer"
	RoleCloseHairContact ContactRole = "close_hair_contact"
	RoleSchoolCamp       ContactRole = "school_or_camp"
	RoleCoParentHome     ContactRole = "co_parent_home"
)

// Contact records a person or setting that may need inspection/communication.
type Contact struct {
	Name           string
	Role           ContactRole
	LiveLiceSeen   bool
	NitsSeen       bool
	AlreadyTreated bool
}

// ContactPlan is a conservative action for a contact.
type ContactPlan struct {
	Name   string
	Role   ContactRole
	Action string
}

// TimelineItem is a calendar/checklist entry.
type TimelineItem struct {
	DayOffset int
	Date      time.Time
	Title     string
	Details   string
}

// Plan is the deterministic output card.
type Plan struct {
	PersonID        string
	Evidence        EvidenceStatus
	Decision        DecisionLane
	RouteReasons    []string
	Timeline        []TimelineItem
	Contacts        []ContactPlan
	CombingSteps    []string
	Environment     []string
	SchoolMessage   string
	CoParentMessage string
	Disclaimers     []string
}

// ClassifyEvidence separates live lice, nits-only, uncertain evidence, and monitor cases.
func ClassifyEvidence(c LiceCase) EvidenceStatus {
	if c.LiveLiceSeen {
		return EvidenceLiveLice
	}
	conf := strings.ToLower(strings.TrimSpace(c.InspectorConfidence))
	if c.NitsCloseToScalp {
		return EvidenceNitsOnly
	}
	if c.LooseDebrisOnly && !c.NitsFartherOut {
		return EvidenceMonitor
	}
	if c.NitsFartherOut && !c.NitsCloseToScalp {
		return EvidenceMonitor
	}
	if conf == "low" || conf == "" || len(c.SymptomNotes) > 0 {
		return EvidenceUncertain
	}
	return EvidenceMonitor
}

// Decide chooses the planning lane and honors route-away boundaries first.
func Decide(c LiceCase) DecisionLane {
	if len(c.RouteAway.Reasons()) > 0 || c.AgeBand == AgeInfant || c.AgeBand == AgeUnderTwo {
		return LaneRouteAway
	}
	switch ClassifyEvidence(c) {
	case EvidenceLiveLice:
		return LaneLikelyActive
	case EvidenceNitsOnly, EvidenceMonitor:
		return LaneInspectMonitor
	default:
		return LaneUncertainInspect
	}
}

// BuildPlan creates a household/school readiness card. It does not diagnose or prescribe.
func BuildPlan(c LiceCase, product TreatmentProduct, contacts []Contact, start time.Time) Plan {
	if start.IsZero() {
		start = time.Now()
	}
	reasons := c.RouteAway.Reasons()
	if c.AgeBand == AgeInfant || c.AgeBand == AgeUnderTwo {
		reasons = appendUnique(reasons, "young child or product age-limit question")
	}
	p := Plan{
		PersonID:     c.PersonID,
		Evidence:     ClassifyEvidence(c),
		Decision:     Decide(c),
		RouteReasons: reasons,
		Timeline:     TreatmentTimeline(c, product, start),
		Contacts:     PlanContacts(contacts),
		CombingSteps: CombingWorkflow(),
		Environment:  MinimalEnvironmentActions(),
		Disclaimers:  SafetyDisclaimers(),
	}
	p.SchoolMessage = SchoolMessage(c.PersonID, p.Evidence, p.Decision)
	p.CoParentMessage = CoParentMessage(c.PersonID, p.Evidence, p.Decision, p.Timeline)
	return p
}

// TreatmentTimeline builds label-first timing reminders.
func TreatmentTimeline(c LiceCase, product TreatmentProduct, start time.Time) []TimelineItem {
	var items []TimelineItem
	evidence := ClassifyEvidence(c)
	if evidence == EvidenceLiveLice {
		items = append(items, item(0, start, "Confirm label and coordinate same-day plan", "If using an OTC or prescribed product, follow the product label/clinician exactly; treat active cases and indicated bed-sharing contacts at the same time."))
	} else {
		items = append(items, item(0, start, "Inspect and record evidence", "No live lice were recorded; recheck with a fine-tooth comb and avoid automatic medication unless live lice or local clinician/school-nurse guidance supports it."))
	}
	items = append(items, item(1, start, "Comb and comfort check", "Section hair, clean the comb between passes, record live lice separately from nits, and stop for comfort breaks."))
	items = append(items, item(2, start, "Recheck close contacts", "Inspect household members and recent close hair-to-hair or bed-sharing contacts."))
	if evidence == EvidenceLiveLice {
		switch product.OvicidalStatus {
		case OvicidalNo:
			min, max := normalizedWindow(product.LabelRetreatmentMinDays, product.LabelRetreatmentMaxDays, 7, 10)
			items = append(items, item(min, start, "Label-based retreatment window opens", fmt.Sprintf("For non-ovicidal/egg-uncertain products, follow the label/clinician; many labels use a %d-%d day window.", min, max)))
			if max != min {
				items = append(items, item(max, start, "Label-based retreatment window closes", "Do not dose repeatedly outside the label; ask a pharmacist/clinician if live lice persist."))
			}
		case OvicidalUnknown:
			items = append(items, item(0, start, "Ask label/pharmacist about egg activity", "Ovicidal status is unknown, so Pediculia will not invent a retreatment interval."))
		case OvicidalYes:
			items = append(items, item(7, start, "Recheck after treatment", "Recheck for live lice; retreat only if the product label or clinician says to."))
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].DayOffset < items[j].DayOffset })
	return items
}

func item(offset int, start time.Time, title, details string) TimelineItem {
	return TimelineItem{DayOffset: offset, Date: start.AddDate(0, 0, offset), Title: title, Details: details}
}

func normalizedWindow(min, max, fallbackMin, fallbackMax int) (int, int) {
	if min <= 0 {
		min = fallbackMin
	}
	if max <= 0 {
		max = fallbackMax
	}
	if max < min {
		max = min
	}
	return min, max
}

// PlanContacts focuses on inspection and simultaneous treatment only when indicated.
func PlanContacts(contacts []Contact) []ContactPlan {
	plans := make([]ContactPlan, 0, len(contacts))
	for _, c := range contacts {
		action := "inspect with comb; monitor without blame"
		if c.LiveLiceSeen {
			action = "active evidence: coordinate label-based treatment at the same time as other active/indicated people"
		}
		if c.Role == RoleBedSharer && !c.LiveLiceSeen {
			action = "bed-sharing contact: inspect carefully and follow clinician/product guidance on whether simultaneous treatment is indicated"
		}
		if c.Role == RoleSchoolCamp {
			action = "send factual notice if required; follow local school/camp policy without making medical claims"
		}
		if c.Role == RoleCoParentHome {
			action = "share factual handoff: evidence, inspection date, label timing, and recheck plan"
		}
		plans = append(plans, ContactPlan{Name: c.Name, Role: c.Role, Action: action})
	}
	return plans
}

func CombingWorkflow() []string {
	return []string{
		"Use bright light and a fine-tooth/nit comb; nits are typically firmly attached unlike loose debris.",
		"Divide hair into sections; for long, thick, or curly hair, use smaller sections and planned comfort breaks.",
		"Comb from scalp outward, wipe/clean comb between passes, and record live lice separately from nits.",
		"Avoid painful over-combing; pause for child comfort and resume from the last completed section.",
	}
}

func MinimalEnvironmentActions() []string {
	return []string{
		"Focus on recently used bedding, pillowcases, hats, clothing, combs, and brushes; avoid panic cleaning.",
		"Do not use foggers, pesticide room sprays, kerosene/gasoline, industrial pesticides, or pet treatments for human head lice.",
		"Human head lice crawl; they do not hop or fly, and pets do not carry human head lice.",
		"Follow public-health/local guidance for laundry or vacuuming; avoid weeks-long toy quarantine unless a clinician/school policy specifically requires it.",
	}
}

func SafetyDisclaimers() []string {
	return []string{
		"Pediculia is educational planning support, not a medical diagnosis, prescription, or guarantee of eradication.",
		"Product label, pharmacist/clinician instructions, and local school/camp policy override this checklist.",
		"Do not repeat dosing, mix products, use home remedies, or apply off-label treatments unless directed by a qualified professional.",
		"Seek clinician/pharmacist/school-nurse guidance for young children, pregnancy questions, allergy, scalp infection/sores, eye exposure, treatment failure, suspected resistance, or policy disputes.",
		"Lice are common and are not evidence of poor hygiene, parenting failure, or pet infestation.",
	}
}

func SchoolMessage(person string, evidence EvidenceStatus, lane DecisionLane) string {
	name := cleanName(person)
	return fmt.Sprintf("Hello, this is a factual lice-readiness update for %s. evidence=%s. Current lane: %s. We are inspecting/rechecking, following product-label or clinician guidance where relevant, and will follow local school/camp policy. Please share any required return or nurse-check procedure. Lice are common and this note is shared without blame or stigma.", name, evidence, lane)
}

func CoParentMessage(person string, evidence EvidenceStatus, lane DecisionLane, timeline []TimelineItem) string {
	name := cleanName(person)
	var next string
	if len(timeline) > 0 {
		next = fmt.Sprintf(" Next step: %s on %s.", timeline[0].Title, timeline[0].Date.Format("2006-01-02"))
	}
	return fmt.Sprintf("Lice-readiness handoff for %s: evidence=%s, plan=%s.%s Please inspect close contacts, record live lice separately from nits, and follow product labels/clinician/school guidance rather than extra dosing or panic cleaning.", name, evidence, lane, next)
}

func cleanName(s string) string {
	if strings.TrimSpace(s) == "" {
		return "the child/person"
	}
	return strings.TrimSpace(s)
}

func appendUnique(xs []string, x string) []string {
	for _, v := range xs {
		if v == x {
			return xs
		}
	}
	return append(xs, x)
}
