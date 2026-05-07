# Pediculia

Pediculia is a Go library for calm, conservative head-lice household and school readiness planning. It turns a suspected or confirmed lice event into deterministic checklist outputs: evidence classification, route-away boundaries, combing/recheck timeline, contact cohort planning, school/co-parent handoff text, minimal environment actions, and safety disclaimers.

The module path is:

```text
github.com/mojomast/pediculiaussy
```

## What it does

Pediculia focuses on practical planning, not diagnosis or prescribing:

- Classifies evidence as live lice, nits-only, uncertain, or monitor/no-live-lice.
- Routes away to a clinician, pharmacist, or school nurse for young children, scalp sores/infection, allergy concerns, eye exposure, treatment failure, pregnancy/breastfeeding questions, product misuse, repeated live lice after treatment, or school-policy conflict.
- Generates label-first timelines for inspection, combing, contact recheck, and product-dependent recheck/retreatment windows.
- Keeps unknown ovicidal status conservative: it asks the user to follow the product label/pharmacist rather than inventing a timing interval.
- Plans household, bed-sharing, close hair-contact, school/camp, and co-parent contact actions.
- Produces factual, non-shaming school and co-parent messages.
- Blocks unsafe environmental overreaction such as foggers, pesticide sprays, kerosene/gasoline, pet treatment, or repeated unlabeled dosing.

## Install

As a library dependency:

```bash
go get github.com/mojomast/pediculiaussy
```

For local development from this repository:

```bash
git clone <repo-url>
cd pediculia
go test ./...
```

## Library usage

```go
package main

import (
    "fmt"
    "time"

    pediculia "github.com/mojomast/pediculiaussy"
)

func main() {
    start := time.Date(2026, 5, 6, 18, 0, 0, 0, time.Local)

    c := pediculia.LiceCase{
        PersonID:            "child-1",
        AgeBand:             pediculia.AgeChild,
        LiveLiceSeen:        true,
        InspectorConfidence: "high",
    }

    product := pediculia.TreatmentProduct{
        Name:                    "label product",
        OvicidalStatus:          pediculia.OvicidalNo,
        LabelRetreatmentMinDays: 7,
        LabelRetreatmentMaxDays: 10,
    }

    contacts := []pediculia.Contact{
        {Name: "sibling", Role: pediculia.RoleBedSharer},
        {Name: "classroom", Role: pediculia.RoleSchoolCamp},
    }

    plan := pediculia.BuildPlan(c, product, contacts, start)
    fmt.Println(plan.Decision)
    fmt.Println(plan.SchoolMessage)
    for _, item := range plan.Timeline {
        fmt.Printf("day %+d: %s\n", item.DayOffset, item.Title)
    }
}
```

## Core API

- `ClassifyEvidence(LiceCase) EvidenceStatus`
- `Decide(LiceCase) DecisionLane`
- `BuildPlan(LiceCase, TreatmentProduct, []Contact, time.Time) Plan`
- `TreatmentTimeline(LiceCase, TreatmentProduct, time.Time) []TimelineItem`
- `PlanContacts([]Contact) []ContactPlan`
- `CombingWorkflow() []string`
- `MinimalEnvironmentActions() []string`
- `SafetyDisclaimers() []string`
- `SchoolMessage(...) string`
- `CoParentMessage(...) string`

All logic uses the Go standard library only.

## Tests

Run:

```bash
export PATH="$HOME/.local/go-toolchain/go/bin:$HOME/go/bin:$PATH"
go mod tidy
go test ./...
```

The test suite is table-driven and covers route-away flags, live-lice plans, nits-only monitoring, uncertain evidence, label-based retreatment windows, unknown/ovicidal product timing, contact cohorts, school/co-parent messages, combing workflow, and safety disclaimers.

## Safety boundaries

Pediculia is intentionally conservative:

- It is educational planning support, not a medical diagnosis, prescription, or guarantee of eradication.
- Product labels, pharmacist/clinician directions, and local school/camp policy override the library output.
- It does not recommend off-label timing, repeated unlabeled dosing, mixing products, home remedies, industrial pesticides, foggers, or pet treatment.
- It does not diagnose dermatitis, fungal disease, dandruff, scabies, bedbugs, allergy, alopecia, or other scalp conditions.
- It routes away for young children, pregnancy/breastfeeding or caregiver medical questions, scalp sores/infection, allergy/sensitivity, eye exposure, treatment failure, suspected resistance, product misuse, and policy disputes.
- It uses anti-stigma language: head lice are common, crawl rather than hop/fly, and are not evidence of poor hygiene or parenting failure.
