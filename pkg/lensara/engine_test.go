package lensara

import "testing"

func TestRedFlagOverridesEverything(t *testing.T) {
	req := SampleRequest()
	req.Comfort.Pain = true
	a := Assess(req)
	if a.StateLabel != "stop-and-call boundary" {
		t.Fatalf("got %s", a.StateLabel)
	}
	if a.Scores.RedFlag != 100 || a.EscalationReason == "" {
		t.Fatalf("missing red flag: %+v", a)
	}
}

func TestWaterExposureNeverDowngrades(t *testing.T) {
	req := AssessmentRequest{Profile: LensProfile{ReplacementScheduleDays: 30, DaysIntoCycle: 2, BackupGlasses: true}, Care: CareStep{Handwash: true, RubRinse: true, FreshSolution: true, CaseAirDry: true}, Events: RiskEvent{Swim: true}}
	a := Assess(req)
	if a.StateLabel != "water-exposure boundary" {
		t.Fatalf("got %s scores %+v", a.StateLabel, a.Scores)
	}
}

func TestReplacementDrift(t *testing.T) {
	req := AssessmentRequest{Profile: LensProfile{ReplacementScheduleDays: 14, DaysIntoCycle: 20}, Care: CareStep{Handwash: true, RubRinse: true, FreshSolution: true, CaseAirDry: true}, Comfort: ComfortSignal{Blur: true, ComfortImprovesFresh: true}}
	a := Assess(req)
	if a.StateLabel != "deposit/replacement suspicion" {
		t.Fatalf("got %s %+v", a.StateLabel, a.Scores)
	}
}

func TestHygieneGap(t *testing.T) {
	req := AssessmentRequest{Profile: LensProfile{LensCategory: "soft", ReplacementScheduleDays: 30, DaysIntoCycle: 4, CaseAgeDays: 140}, Care: CareStep{ToppedOff: true, FreshSolution: false, Handwash: false, CaseAirDry: false}}
	a := Assess(req)
	if a.StateLabel != "hygiene process gap" {
		t.Fatalf("got %s %+v", a.StateLabel, a.Scores)
	}
}

func TestRoutineComfortLoad(t *testing.T) {
	req := AssessmentRequest{Profile: LensProfile{ReplacementScheduleDays: 30, DaysIntoCycle: 4, BackupGlasses: true}, Wear: WearDay{WearHours: 11, ScreenLoad: "high", DryAir: true}, Care: CareStep{Handwash: true, RubRinse: true, FreshSolution: true, CaseAirDry: true}, Comfort: ComfortSignal{DrynessAfterHours: 9}}
	a := Assess(req)
	if a.StateLabel != "routine comfort load" {
		t.Fatalf("got %s %+v", a.StateLabel, a.Scores)
	}
}

func TestOvernightPermissionReducesButDoesNotEraseLoad(t *testing.T) {
	req := AssessmentRequest{Profile: LensProfile{ReplacementScheduleDays: 30, DaysIntoCycle: 3, OvernightPermission: true, BackupGlasses: true}, Wear: WearDay{NapOrSleep: true}, Care: CareStep{Handwash: true, RubRinse: true, FreshSolution: true, CaseAirDry: true}}
	a := Assess(req)
	if a.Scores.WearLoad >= 45 {
		t.Fatalf("permission should reduce score: %+v", a.Scores)
	}
	if a.StateLabel == "stop-and-call boundary" {
		t.Fatal("nap alone is not red flag")
	}
}

func TestNoOvernightPermissionAddsHighLoad(t *testing.T) {
	req := AssessmentRequest{Profile: LensProfile{ReplacementScheduleDays: 30, DaysIntoCycle: 3, BackupGlasses: true}, Wear: WearDay{NapOrSleep: true}, Care: CareStep{Handwash: true, RubRinse: true, FreshSolution: true, CaseAirDry: true}}
	a := Assess(req)
	if a.Scores.WearLoad < 45 {
		t.Fatalf("expected high load: %+v", a.Scores)
	}
}

func TestDefaultScheduleNormalization(t *testing.T) {
	a := Assess(AssessmentRequest{Care: CareStep{Handwash: true, RubRinse: true, FreshSolution: true, CaseAirDry: true}})
	if a.CarePacket.Schedule != "day 0 of 30-day replacement schedule" {
		t.Fatal(a.CarePacket.Schedule)
	}
}

func TestCarePacketIncludesExposures(t *testing.T) {
	req := SampleRequest()
	req.Events.TapWaterRinse = true
	req.Comfort.OneEye = true
	a := Assess(req)
	if len(a.CarePacket.Exposures) == 0 || len(a.CarePacket.Symptoms) == 0 {
		t.Fatalf("packet missing detail: %+v", a.CarePacket)
	}
}

func TestConservativeStepsNeverExtendWear(t *testing.T) {
	steps := ConservativeSteps("deposit/replacement suspicion", ScoreBreakdown{})
	joined := ""
	for _, s := range steps {
		joined += s
	}
	if contains(joined, "wear longer") || contains(joined, "extend") {
		t.Fatal(joined)
	}
}

func contains(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && (s == sub || contains(s[1:], sub) || s[:len(sub)] == sub))
}
