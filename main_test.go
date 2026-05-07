package pediculia

import (
	"strings"
	"testing"
	"time"
)

func TestClassifyEvidenceTable(t *testing.T) {
	tests := []struct {
		name string
		in   LiceCase
		want EvidenceStatus
	}{
		{"live lice wins", LiceCase{LiveLiceSeen: true, NitsCloseToScalp: true, InspectorConfidence: "high"}, EvidenceLiveLice},
		{"close nits only", LiceCase{NitsCloseToScalp: true, InspectorConfidence: "high"}, EvidenceNitsOnly},
		{"farther old nits monitor", LiceCase{NitsFartherOut: true, InspectorConfidence: "high"}, EvidenceMonitor},
		{"loose debris monitor", LiceCase{LooseDebrisOnly: true, InspectorConfidence: "high"}, EvidenceMonitor},
		{"low confidence uncertain", LiceCase{InspectorConfidence: "low"}, EvidenceUncertain},
		{"symptoms no evidence uncertain", LiceCase{InspectorConfidence: "medium", SymptomNotes: []string{"itching"}}, EvidenceUncertain},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ClassifyEvidence(tt.in); got != tt.want {
				t.Fatalf("ClassifyEvidence()=%s want %s", got, tt.want)
			}
		})
	}
}

func TestDecideRouteAwayTable(t *testing.T) {
	tests := []struct {
		name   string
		in     LiceCase
		reason string
	}{
		{"infant", LiceCase{AgeBand: AgeInfant, LiveLiceSeen: true}, "young child"},
		{"scalp sores", LiceCase{RouteAway: RouteAway{ScalpSoresOrInfection: true}}, "scalp sores"},
		{"allergy", LiceCase{RouteAway: RouteAway{AllergyConcern: true}}, "allergy"},
		{"eye exposure", LiceCase{RouteAway: RouteAway{EyeExposure: true}}, "eye exposure"},
		{"treatment failure", LiceCase{RouteAway: RouteAway{TreatmentFailure: true}}, "treatment failure"},
		{"pregnancy question", LiceCase{RouteAway: RouteAway{PregnancyQuestion: true}}, "pregnancy"},
		{"school conflict", LiceCase{RouteAway: RouteAway{SchoolPolicyConflict: true}}, "school"},
		{"product misuse", LiceCase{RouteAway: RouteAway{ProductMisuse: true}}, "misuse"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Decide(tt.in); got != LaneRouteAway {
				t.Fatalf("Decide()=%s want route-away", got)
			}
			plan := BuildPlan(tt.in, TreatmentProduct{}, nil, fixedStart())
			if !containsJoined(plan.RouteReasons, tt.reason) {
				t.Fatalf("route reasons %v do not contain %q", plan.RouteReasons, tt.reason)
			}
		})
	}
}

func TestLiveLiceCaseCreatesActivePlanAndRetreatmentWindow(t *testing.T) {
	plan := BuildPlan(
		LiceCase{PersonID: "Ari", AgeBand: AgeChild, LiveLiceSeen: true, InspectorConfidence: "high"},
		TreatmentProduct{Name: "label product", OvicidalStatus: OvicidalNo, LabelRetreatmentMinDays: 8, LabelRetreatmentMaxDays: 9},
		[]Contact{{Name: "Sam", Role: RoleBedSharer}, {Name: "Lee", Role: RoleHousehold, LiveLiceSeen: true}},
		fixedStart(),
	)
	if plan.Decision != LaneLikelyActive {
		t.Fatalf("Decision=%s", plan.Decision)
	}
	if plan.Evidence != EvidenceLiveLice {
		t.Fatalf("Evidence=%s", plan.Evidence)
	}
	assertTimeline(t, plan.Timeline, 8, "retreatment window opens")
	assertTimeline(t, plan.Timeline, 9, "retreatment window closes")
	if !containsContactAction(plan.Contacts, "Sam", "bed-sharing") {
		t.Fatalf("missing bed-sharing plan: %+v", plan.Contacts)
	}
	if !containsContactAction(plan.Contacts, "Lee", "coordinate label-based treatment") {
		t.Fatalf("missing active contact plan: %+v", plan.Contacts)
	}
}

func TestNitsOnlyAvoidsAutomaticMedication(t *testing.T) {
	plan := BuildPlan(LiceCase{PersonID: "Bea", AgeBand: AgeChild, NitsCloseToScalp: true, InspectorConfidence: "high"}, TreatmentProduct{OvicidalStatus: OvicidalNo}, nil, fixedStart())
	if plan.Decision != LaneInspectMonitor {
		t.Fatalf("Decision=%s", plan.Decision)
	}
	if plan.Evidence != EvidenceNitsOnly {
		t.Fatalf("Evidence=%s", plan.Evidence)
	}
	if !containsTimelineDetail(plan.Timeline, "avoid automatic medication") {
		t.Fatalf("timeline did not caution against automatic medication: %+v", plan.Timeline)
	}
}

func TestUncertainEvidenceRoutesToReinspectOrNurse(t *testing.T) {
	plan := BuildPlan(LiceCase{PersonID: "Cy", AgeBand: AgeChild, InspectorConfidence: "low", SymptomNotes: []string{"itchy"}}, TreatmentProduct{}, nil, fixedStart())
	if plan.Decision != LaneUncertainInspect {
		t.Fatalf("Decision=%s", plan.Decision)
	}
	if plan.Evidence != EvidenceUncertain {
		t.Fatalf("Evidence=%s", plan.Evidence)
	}
	if !strings.Contains(plan.SchoolMessage, "uncertain") {
		t.Fatalf("school message should state uncertain evidence: %s", plan.SchoolMessage)
	}
}

func TestUnknownOvicidalStatusDoesNotInventInterval(t *testing.T) {
	plan := BuildPlan(LiceCase{AgeBand: AgeChild, LiveLiceSeen: true}, TreatmentProduct{OvicidalStatus: OvicidalUnknown}, nil, fixedStart())
	if !containsTimelineDetail(plan.Timeline, "will not invent a retreatment interval") {
		t.Fatalf("unknown ovicidal timeline unsafe: %+v", plan.Timeline)
	}
	if containsTimelineTitle(plan.Timeline, "window opens") {
		t.Fatalf("unknown ovicidal should not create a retreatment window: %+v", plan.Timeline)
	}
}

func TestOvicidalProductUsesRecheckOnly(t *testing.T) {
	plan := BuildPlan(LiceCase{AgeBand: AgeChild, LiveLiceSeen: true}, TreatmentProduct{OvicidalStatus: OvicidalYes}, nil, fixedStart())
	assertTimeline(t, plan.Timeline, 7, "Recheck after treatment")
	if containsTimelineTitle(plan.Timeline, "window opens") {
		t.Fatalf("ovicidal product should not schedule window: %+v", plan.Timeline)
	}
}

func TestDefaultNonOvicidalRetreatmentWindow(t *testing.T) {
	plan := BuildPlan(LiceCase{AgeBand: AgeChild, LiveLiceSeen: true}, TreatmentProduct{OvicidalStatus: OvicidalNo}, nil, fixedStart())
	assertTimeline(t, plan.Timeline, 7, "window opens")
	assertTimeline(t, plan.Timeline, 10, "window closes")
}

func TestContactCohortPlanningTable(t *testing.T) {
	contacts := []Contact{
		{Name: "Household", Role: RoleHousehold},
		{Name: "Bed", Role: RoleBedSharer},
		{Name: "School", Role: RoleSchoolCamp},
		{Name: "Co", Role: RoleCoParentHome},
	}
	plans := PlanContacts(contacts)
	checks := map[string]string{"Household": "inspect", "Bed": "bed-sharing", "School": "local school", "Co": "factual handoff"}
	for name, want := range checks {
		if !containsContactAction(plans, name, want) {
			t.Fatalf("contact %s action missing %q in %+v", name, want, plans)
		}
	}
}

func TestMessagesAreFactualNonShamingAndPolicyAware(t *testing.T) {
	plan := BuildPlan(LiceCase{PersonID: "Dana", AgeBand: AgeChild, LiveLiceSeen: true}, TreatmentProduct{OvicidalStatus: OvicidalUnknown}, nil, fixedStart())
	for _, msg := range []string{plan.SchoolMessage, plan.CoParentMessage} {
		for _, want := range []string{"Dana", "evidence=", "label", "school"} {
			if !strings.Contains(msg, want) {
				t.Fatalf("message %q missing %q", msg, want)
			}
		}
	}
	if !strings.Contains(plan.SchoolMessage, "without blame or stigma") {
		t.Fatalf("school message lacks anti-stigma language: %s", plan.SchoolMessage)
	}
}

func TestSafetyDisclaimersBlockUnsafeClaims(t *testing.T) {
	plan := BuildPlan(LiceCase{AgeBand: AgeChild, LiveLiceSeen: true}, TreatmentProduct{}, nil, fixedStart())
	joined := strings.ToLower(strings.Join(append(plan.Disclaimers, plan.Environment...), " "))
	for _, want := range []string{"not a medical diagnosis", "product label", "do not repeat dosing", "foggers", "kerosene", "pet treatments", "not evidence of poor hygiene"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("safety text missing %q in %s", want, joined)
		}
	}
}

func TestCombingWorkflowSupportsSectioningBreaksAndSeparateCounts(t *testing.T) {
	steps := strings.ToLower(strings.Join(CombingWorkflow(), " "))
	for _, want := range []string{"sections", "comfort breaks", "live lice separately from nits", "clean"} {
		if !strings.Contains(steps, want) {
			t.Fatalf("combing workflow missing %q in %s", want, steps)
		}
	}
}

func fixedStart() time.Time { return time.Date(2026, 5, 6, 9, 0, 0, 0, time.UTC) }

func assertTimeline(t *testing.T, items []TimelineItem, day int, titleFragment string) {
	t.Helper()
	for _, it := range items {
		if it.DayOffset == day && strings.Contains(strings.ToLower(it.Title), strings.ToLower(titleFragment)) {
			return
		}
	}
	t.Fatalf("timeline missing day %d title containing %q: %+v", day, titleFragment, items)
}

func containsTimelineDetail(items []TimelineItem, frag string) bool {
	for _, it := range items {
		if strings.Contains(strings.ToLower(it.Details), strings.ToLower(frag)) {
			return true
		}
	}
	return false
}

func containsTimelineTitle(items []TimelineItem, frag string) bool {
	for _, it := range items {
		if strings.Contains(strings.ToLower(it.Title), strings.ToLower(frag)) {
			return true
		}
	}
	return false
}

func containsContactAction(plans []ContactPlan, name, frag string) bool {
	for _, p := range plans {
		if p.Name == name && strings.Contains(strings.ToLower(p.Action), strings.ToLower(frag)) {
			return true
		}
	}
	return false
}

func containsJoined(items []string, frag string) bool {
	return strings.Contains(strings.ToLower(strings.Join(items, " ")), strings.ToLower(frag))
}
