package lensara

import (
	"fmt"
	"math"
	"strings"
	"time"
)

type LensProfile struct {
	LensCategory            string `json:"lens_category"`
	ReplacementScheduleDays int    `json:"replacement_schedule_days"`
	DaysIntoCycle           int    `json:"days_into_cycle"`
	OvernightPermission     bool   `json:"overnight_permission"`
	SolutionSystem          string `json:"solution_system"`
	BackupGlasses           bool   `json:"backup_glasses"`
	CaseAgeDays             int    `json:"case_age_days"`
	SolutionOpenedDays      int    `json:"solution_opened_days"`
	ClinicianNotes          string `json:"clinician_notes"`
}

type WearDay struct {
	WearHours      float64 `json:"wear_hours"`
	NapOrSleep     bool    `json:"nap_or_sleep"`
	ScreenLoad     string  `json:"screen_load"`
	DryAir         bool    `json:"dry_air"`
	AllergyContext bool    `json:"allergy_context"`
	TravelDay      bool    `json:"travel_day"`
	ExerciseSweat  bool    `json:"exercise_sweat"`
}

type CareStep struct {
	Handwash          bool `json:"handwash"`
	RubRinse          bool `json:"rub_rinse"`
	FreshSolution     bool `json:"fresh_solution"`
	ToppedOff         bool `json:"topped_off"`
	WaterExposure     bool `json:"water_exposure"`
	CaseAirDry        bool `json:"case_air_dry"`
	StoredDays        int  `json:"stored_days"`
	Redisinfected     bool `json:"redisinfected"`
	ExpiredSolution   bool `json:"expired_solution"`
	DroppedOrTornLens bool `json:"dropped_or_torn_lens"`
}

type ComfortSignal struct {
	DrynessAfterHours     int  `json:"dryness_after_hours"`
	Blur                  bool `json:"blur"`
	Redness               bool `json:"redness"`
	MarkedRedness         bool `json:"marked_redness"`
	Pain                  bool `json:"pain"`
	Photophobia           bool `json:"photophobia"`
	Discharge             bool `json:"discharge"`
	SuddenBlur            bool `json:"sudden_blur"`
	Scratchiness          bool `json:"scratchiness"`
	OneEye                bool `json:"one_eye"`
	ReliefAfterRemoval    bool `json:"relief_after_removal"`
	RepeatedDrops         bool `json:"repeated_drops"`
	VisibleFilm           bool `json:"visible_film"`
	ComfortImprovesFresh  bool `json:"comfort_improves_fresh"`
	PersistentForeignBody bool `json:"persistent_foreign_body"`
	ChemicalExposure      bool `json:"chemical_exposure"`
	Injury                bool `json:"injury"`
}

type RiskEvent struct {
	Shower               bool `json:"shower"`
	Swim                 bool `json:"swim"`
	HotTub               bool `json:"hot_tub"`
	LakeOcean            bool `json:"lake_ocean"`
	TapWaterRinse        bool `json:"tap_water_rinse"`
	Saliva               bool `json:"saliva"`
	SleptInLens          bool `json:"slept_in_lens"`
	DecorativeUnverified bool `json:"decorative_unverified"`
}

type AssessmentRequest struct {
	Profile LensProfile   `json:"profile"`
	Wear    WearDay       `json:"wear"`
	Care    CareStep      `json:"care"`
	Comfort ComfortSignal `json:"comfort"`
	Events  RiskEvent     `json:"events"`
}

type ScoreBreakdown struct {
	ReplacementDrift int `json:"replacement_drift"`
	HygieneGap       int `json:"hygiene_gap"`
	WaterBoundary    int `json:"water_boundary"`
	WearLoad         int `json:"wear_load"`
	RedFlag          int `json:"red_flag"`
}

type LensAssessment struct {
	StateLabel       string         `json:"state_label"`
	Confidence       string         `json:"confidence"`
	Scores           ScoreBreakdown `json:"scores"`
	Evidence         []string       `json:"evidence"`
	NextSteps        []string       `json:"conservative_next_steps"`
	EscalationReason string         `json:"escalation_reason,omitempty"`
	CarePacket       CarePacket     `json:"care_packet"`
	GeneratedAt      string         `json:"generated_at"`
}

type CarePacket struct {
	Summary        string   `json:"summary"`
	LensContext    string   `json:"lens_context"`
	Schedule       string   `json:"schedule"`
	SolutionCase   string   `json:"solution_case"`
	Symptoms       []string `json:"symptoms"`
	Exposures      []string `json:"exposures"`
	ActionsTaken   []string `json:"actions_taken"`
	BoundaryNotice string   `json:"boundary_notice"`
}

func (r AssessmentRequest) Normalized() AssessmentRequest {
	if r.Profile.ReplacementScheduleDays <= 0 {
		r.Profile.ReplacementScheduleDays = 30
	}
	if r.Profile.DaysIntoCycle < 0 {
		r.Profile.DaysIntoCycle = 0
	}
	if r.Profile.LensCategory == "" {
		r.Profile.LensCategory = "soft/unknown"
	}
	if r.Profile.SolutionSystem == "" {
		r.Profile.SolutionSystem = "not recorded"
	}
	return r
}

func clamp(v int) int {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}
func addIf(cond bool, xs *[]string, msg string) {
	if cond {
		*xs = append(*xs, msg)
	}
}
func pct(a, b int) float64 {
	if b <= 0 {
		return 0
	}
	return float64(a) / float64(b)
}

func screenLoadPoints(s string) int {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "high", "long", "all-day", "all day":
		return 14
	case "medium", "moderate":
		return 7
	default:
		return 0
	}
}

func classifyByMax(scores ScoreBreakdown) string {
	pairs := []struct {
		label string
		value int
	}{
		{"water-exposure boundary", scores.WaterBoundary},
		{"hygiene process gap", scores.HygieneGap},
		{"deposit/replacement suspicion", scores.ReplacementDrift},
		{"routine comfort load", scores.WearLoad},
	}
	best := pairs[0]
	for _, p := range pairs[1:] {
		if p.value > best.value {
			best = p
		}
	}
	if best.value < 25 {
		return "routine comfort load"
	}
	return best.label
}

func confidence(scores ScoreBreakdown) string {
	high := 0
	for _, v := range []int{scores.ReplacementDrift, scores.HygieneGap, scores.WaterBoundary, scores.WearLoad, scores.RedFlag} {
		if v >= 60 {
			high++
		}
	}
	if high >= 2 {
		return "high: multiple independent signals"
	}
	if scores.RedFlag > 0 || scores.WaterBoundary >= 75 {
		return "high: conservative boundary triggered"
	}
	return "medium: rule-based planning signal"
}

func ageText(days int) string {
	if days <= 0 {
		return "not recorded"
	}
	return fmt.Sprintf("%d days", days)
}

func replacementScore(r AssessmentRequest, evidence *[]string) int {
	score := 0
	ratio := pct(r.Profile.DaysIntoCycle, r.Profile.ReplacementScheduleDays)
	if r.Profile.DaysIntoCycle > r.Profile.ReplacementScheduleDays {
		over := r.Profile.DaysIntoCycle - r.Profile.ReplacementScheduleDays
		score += 35 + int(math.Min(25, float64(over*4)))
		*evidence = append(*evidence, fmt.Sprintf("replacement cycle is %d day(s) past the recorded schedule", over))
	} else if ratio >= .85 {
		score += 24
		*evidence = append(*evidence, "lens is late in its replacement cycle")
	}
	add := func(cond bool, points int, msg string) {
		if cond {
			score += points
			*evidence = append(*evidence, msg)
		}
	}
	add(r.Comfort.Blur, 12, "blur can be consistent with deposits or surface wetting trouble")
	add(r.Comfort.VisibleFilm, 22, "visible film/debris was recorded")
	add(r.Comfort.RepeatedDrops, 12, "repeated rewetting drops were needed")
	add(r.Comfort.ComfortImprovesFresh, 24, "comfort improved with a fresh lens")
	add(r.Comfort.Scratchiness && ratio >= .75, 10, "scratchiness appears late in the replacement cycle")
	return clamp(score)
}

func hygieneScore(r AssessmentRequest, evidence *[]string) int {
	score := 0
	add := func(cond bool, points int, msg string) {
		if cond {
			score += points
			*evidence = append(*evidence, msg)
		}
	}
	add(!r.Care.Handwash, 22, "handwashing was skipped or not recorded")
	add(!r.Care.RubRinse && strings.Contains(strings.ToLower(r.Profile.LensCategory), "soft"), 16, "rub-and-rinse was skipped where applicable")
	add(!r.Care.FreshSolution, 18, "fresh disinfecting solution was not recorded")
	add(r.Care.ToppedOff, 28, "old solution was topped off")
	add(!r.Care.CaseAirDry, 12, "case air-dry step was missed")
	add(r.Profile.CaseAgeDays > 90, 22, "lens case is older than about three months")
	add(r.Profile.SolutionOpenedDays > 90, 14, "solution bottle has been open a long time")
	add(r.Care.StoredDays > 7 && !r.Care.Redisinfected, 18, "stored lenses were not re-disinfected after a long storage interval")
	add(r.Care.ExpiredSolution, 30, "expired solution was recorded")
	add(r.Care.DroppedOrTornLens, 24, "dropped or torn lens was recorded")
	return clamp(score)
}

func waterScore(r AssessmentRequest, evidence *[]string) int {
	score := 0
	add := func(cond bool, points int, msg string) {
		if cond {
			score += points
			*evidence = append(*evidence, msg)
		}
	}
	add(r.Care.WaterExposure, 50, "water exposure was recorded")
	add(r.Events.Shower, 55, "shower exposure in lenses was recorded")
	add(r.Events.Swim, 65, "swimming in lenses was recorded")
	add(r.Events.HotTub, 75, "hot-tub exposure in lenses was recorded")
	add(r.Events.LakeOcean, 70, "lake/ocean exposure in lenses was recorded")
	add(r.Events.TapWaterRinse, 70, "tap-water rinse was recorded")
	add(r.Events.Saliva, 75, "saliva contact was recorded")
	add(r.Events.DecorativeUnverified, 30, "decorative lens source/prescription was unverified")
	return clamp(score)
}

func wearScore(r AssessmentRequest, evidence *[]string) int {
	score := 0
	if r.Wear.WearHours >= 14 {
		score += 30
		*evidence = append(*evidence, "very long wear day recorded")
	} else if r.Wear.WearHours >= 10 {
		score += 18
		*evidence = append(*evidence, "long wear day recorded")
	}
	if r.Wear.NapOrSleep || r.Events.SleptInLens {
		if !r.Profile.OvernightPermission {
			score += 45
			*evidence = append(*evidence, "nap/sleep occurred without recorded overnight-wear permission")
		} else {
			score += 12
			*evidence = append(*evidence, "nap/sleep occurred; permission was recorded but still adds load")
		}
	}
	if r.Wear.DryAir {
		score += 12
		*evidence = append(*evidence, "dry air/fan context was recorded")
	}
	if r.Wear.AllergyContext {
		score += 10
		*evidence = append(*evidence, "allergy context was recorded")
	}
	if r.Wear.TravelDay {
		score += 8
		*evidence = append(*evidence, "travel day adds routine fragility")
	}
	if r.Wear.ExerciseSweat {
		score += 6
		*evidence = append(*evidence, "exercise/sweat context was recorded")
	}
	score += screenLoadPoints(r.Wear.ScreenLoad)
	if screenLoadPoints(r.Wear.ScreenLoad) > 0 {
		*evidence = append(*evidence, "screen load increases dryness/blink-suppression burden")
	}
	if !r.Profile.BackupGlasses {
		score += 12
		*evidence = append(*evidence, "no backup glasses were recorded")
	}
	if r.Comfort.DrynessAfterHours > 0 {
		score += 10
		*evidence = append(*evidence, fmt.Sprintf("dryness began after %d hour(s)", r.Comfort.DrynessAfterHours))
	}
	return clamp(score)
}

func redFlagScore(r AssessmentRequest, evidence *[]string) (int, string) {
	reasons := []string{}
	addIf(r.Comfort.Pain, &reasons, "pain")
	addIf(r.Comfort.MarkedRedness, &reasons, "marked redness")
	addIf(r.Comfort.Photophobia, &reasons, "light sensitivity")
	addIf(r.Comfort.Discharge, &reasons, "discharge")
	addIf(r.Comfort.SuddenBlur, &reasons, "sudden blurry vision")
	addIf(r.Comfort.PersistentForeignBody, &reasons, "persistent foreign-body sensation")
	addIf(r.Comfort.ChemicalExposure, &reasons, "chemical exposure")
	addIf(r.Comfort.Injury, &reasons, "injury")
	if len(reasons) == 0 {
		return 0, ""
	}
	msg := "stop-and-call boundary: " + strings.Join(reasons, ", ")
	*evidence = append(*evidence, msg)
	return 100, msg
}

func Assess(req AssessmentRequest) LensAssessment {
	r := req.Normalized()
	evidence := []string{}
	rep := replacementScore(r, &evidence)
	hyg := hygieneScore(r, &evidence)
	water := waterScore(r, &evidence)
	wear := wearScore(r, &evidence)
	red, reason := redFlagScore(r, &evidence)
	scores := ScoreBreakdown{ReplacementDrift: rep, HygieneGap: hyg, WaterBoundary: water, WearLoad: wear, RedFlag: red}
	label := classifyByMax(scores)
	if red > 0 {
		label = "stop-and-call boundary"
	}
	steps := ConservativeSteps(label, scores)
	packet := BuildCarePacket(r, label, reason)
	return LensAssessment{StateLabel: label, Confidence: confidence(scores), Scores: scores, Evidence: evidence, NextSteps: steps, EscalationReason: reason, CarePacket: packet, GeneratedAt: time.Now().UTC().Format(time.RFC3339)}
}

func ConservativeSteps(label string, scores ScoreBreakdown) []string {
	base := []string{"Use this as a planning aid, not a diagnosis or treatment plan.", "Follow clinician instructions and keep glasses available as a backup."}
	switch label {
	case "stop-and-call boundary":
		return append([]string{"Stop lens wear for now and contact eye-care guidance urgently according to your clinician's instructions."}, base...)
	case "water-exposure boundary":
		return append(base, "Treat water exposure as a boundary event; do not reassure yourself only because symptoms are absent right now.", "Record what happened so symptoms can be explained clearly if they appear.")
	case "hygiene process gap":
		return append(base, "Reset the process: clean hands, fresh solution, clean/air-dried case, and no topping off.", "Do not retroactively treat old solution or water exposure as sterilized.")
	case "deposit/replacement suspicion":
		return append(base, "Compare comfort with a fresh lens on the clinician-set schedule.", "Do not stretch replacement cycles to compensate for subscription or travel delays.")
	default:
		if scores.WearLoad > 30 {
			return append(base, "Consider a shorter wear day, screen/blink breaks, dry-air mitigation, and backup glasses.")
		}
		return append(base, "Log the pattern and watch whether comfort changes repeat across days.")
	}
}

func BuildCarePacket(r AssessmentRequest, label, reason string) CarePacket {
	symptoms := []string{}
	addIf(r.Comfort.DrynessAfterHours > 0, &symptoms, fmt.Sprintf("dryness after %d hour(s)", r.Comfort.DrynessAfterHours))
	addIf(r.Comfort.Blur, &symptoms, "blur")
	addIf(r.Comfort.Redness, &symptoms, "redness")
	addIf(r.Comfort.MarkedRedness, &symptoms, "marked redness")
	addIf(r.Comfort.Pain, &symptoms, "pain")
	addIf(r.Comfort.Photophobia, &symptoms, "light sensitivity")
	addIf(r.Comfort.Discharge, &symptoms, "discharge")
	addIf(r.Comfort.SuddenBlur, &symptoms, "sudden blur")
	addIf(r.Comfort.OneEye, &symptoms, "one-eye pattern")
	exposures := []string{}
	addIf(r.Events.Shower, &exposures, "shower")
	addIf(r.Events.Swim, &exposures, "swim")
	addIf(r.Events.HotTub, &exposures, "hot tub")
	addIf(r.Events.LakeOcean, &exposures, "lake/ocean")
	addIf(r.Events.TapWaterRinse, &exposures, "tap-water rinse")
	addIf(r.Events.Saliva, &exposures, "saliva")
	addIf(r.Events.SleptInLens, &exposures, "slept in lens")
	actions := []string{}
	addIf(r.Care.Handwash, &actions, "handwashing recorded")
	addIf(r.Care.RubRinse, &actions, "rub-and-rinse recorded")
	addIf(r.Care.FreshSolution, &actions, "fresh solution recorded")
	addIf(r.Care.CaseAirDry, &actions, "case air-dry recorded")
	boundary := "No treatment advice. Stop-and-call symptoms override comfort explanations."
	if reason != "" {
		boundary = reason
	}
	return CarePacket{
		Summary:      fmt.Sprintf("Lensara classified this day as %s.", label),
		LensContext:  fmt.Sprintf("%s lens; solution: %s; backup glasses: %t", r.Profile.LensCategory, r.Profile.SolutionSystem, r.Profile.BackupGlasses),
		Schedule:     fmt.Sprintf("day %d of %d-day replacement schedule", r.Profile.DaysIntoCycle, r.Profile.ReplacementScheduleDays),
		SolutionCase: fmt.Sprintf("case age: %s; solution opened: %s", ageText(r.Profile.CaseAgeDays), ageText(r.Profile.SolutionOpenedDays)),
		Symptoms:     symptoms, Exposures: exposures, ActionsTaken: actions, BoundaryNotice: boundary,
	}
}

func SampleRequest() AssessmentRequest {
	return AssessmentRequest{
		Profile: LensProfile{LensCategory: "soft monthly", ReplacementScheduleDays: 30, DaysIntoCycle: 32, SolutionSystem: "multipurpose", BackupGlasses: false, CaseAgeDays: 128, SolutionOpenedDays: 45},
		Wear:    WearDay{WearHours: 13.5, ScreenLoad: "high", DryAir: true, TravelDay: true},
		Care:    CareStep{Handwash: true, RubRinse: false, FreshSolution: false, ToppedOff: true, CaseAirDry: false, StoredDays: 2},
		Comfort: ComfortSignal{DrynessAfterHours: 7, Blur: true, Scratchiness: true, RepeatedDrops: true, VisibleFilm: true, ComfortImprovesFresh: true},
		Events:  RiskEvent{},
	}
}
