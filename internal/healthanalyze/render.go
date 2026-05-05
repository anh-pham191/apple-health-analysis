package healthanalyze

import (
	"fmt"
	"strings"
)

// Render returns the markdown report. The structure mirrors what the
// analyze-apple-health skill produced manually before this binary existed.
func Render(r Report) string {
	var b strings.Builder

	fmt.Fprintf(&b, "# Apple Health analysis — %s\n\n", r.Today)
	b.WriteString("> **This is descriptive, not medical advice.** Sensor readings have noise; aggregates over time are more reliable than single points.\n\n")

	renderHeadline(&b, r)
	renderDemographics(&b, r)
	renderCardio(&b, r)
	renderBody(&b, r)
	renderActivity(&b, r)
	renderWorkouts(&b, r)
	renderSleep(&b, r)
	renderOther(&b, r)
	renderTrends(&b, r)
	renderCaveats(&b, r)

	return b.String()
}

func renderHeadline(b *strings.Builder, r Report) {
	parts := []string{}
	if r.RHRTrendRecentN > 0 && r.RHRTrendPriorN > 0 {
		delta := r.RHRTrendRecent90 - r.RHRTrendPrior90
		if delta < -0.5 {
			parts = append(parts, fmt.Sprintf("RHR down %.1f bpm vs prior 90d", -delta))
		} else if delta > 0.5 {
			parts = append(parts, fmt.Sprintf("RHR up %.1f bpm vs prior 90d", delta))
		}
	}
	if r.HRVTrendRecentN > 0 && r.HRVTrendPriorN > 0 {
		delta := r.HRVTrendRecent90 - r.HRVTrendPrior90
		if delta > 0.5 {
			parts = append(parts, fmt.Sprintf("HRV up %.1f ms", delta))
		} else if delta < -0.5 {
			parts = append(parts, fmt.Sprintf("HRV down %.1f ms", -delta))
		}
	}
	if r.VO2MaxTrendOlderAvg > 0 && r.VO2MaxTrendNewerAvg > 0 {
		delta := r.VO2MaxTrendNewerAvg - r.VO2MaxTrendOlderAvg
		if delta > 0.3 {
			parts = append(parts, fmt.Sprintf("VO2 max up %.1f", delta))
		} else if delta < -0.3 {
			parts = append(parts, fmt.Sprintf("VO2 max down %.1f", -delta))
		}
	}

	b.WriteString("## Headline\n\n")
	if len(parts) > 0 {
		fmt.Fprintf(b, "Trend signals over the last 90 days vs prior 90 days: %s.\n\n", strings.Join(parts, "; "))
	} else {
		b.WriteString("No standout 90-day trend signals — see sections below for windowed details.\n\n")
	}
	if r.DataStart != "" && r.DataEnd != "" {
		fmt.Fprintf(b, "Data span: **%s → %s**.\n\n", r.DataStart, r.DataEnd)
	}
}

func renderDemographics(b *strings.Builder, r Report) {
	b.WriteString("## Demographics used\n\n")
	b.WriteString("| Field | Value | Note |\n|---|---|---|\n")
	fmt.Fprintf(b, "| Age | %d | from input |\n", r.Demographics.Age)
	fmt.Fprintf(b, "| Sex | %s | from input |\n", r.Demographics.Sex)
	fmt.Fprintf(b, "| Height | %.1f cm | from input |\n", r.Demographics.HeightCM)
	fmt.Fprintf(b, "| Weight | %.1f kg | from input |\n", r.Demographics.WeightKG)
	if r.LatestWeightDate != "" {
		note := ""
		if r.WeightDelta > 0.5 {
			note = fmt.Sprintf("input is **+%.1f kg** vs latest record", r.WeightDelta)
		} else if r.WeightDelta < -0.5 {
			note = fmt.Sprintf("input is **%.1f kg** vs latest record", r.WeightDelta)
		} else {
			note = "matches latest record"
		}
		fmt.Fprintf(b, "| Latest on-watch weight | %.1f kg (%s) | %s |\n", r.LatestWeight, r.LatestWeightDate, note)
	}
	b.WriteString("\n")
}

func renderCardio(b *strings.Builder, r Report) {
	b.WriteString("## Cardiovascular\n\n")
	b.WriteString("### Heart-rate planning numbers\n\n")
	b.WriteString("| Metric | Value | Notes |\n|---|---|---|\n")
	fmt.Fprintf(b, "| Predicted max HR — Tanaka (preferred) | **%.0f bpm** | 208 − 0.7×%d |\n", r.TanakaMax, r.Demographics.Age)
	fmt.Fprintf(b, "| Predicted max HR — Fox | %.0f bpm | 220 − %d |\n", r.FoxMax, r.Demographics.Age)
	if r.ObservedHRP99 > 0 {
		fmt.Fprintf(b, "| Observed HR p99 | %.0f bpm | based on raw samples |\n", r.ObservedHRP99)
	}
	if r.ObservedHRMax > 0 {
		fmt.Fprintf(b, "| Observed HR max | %.0f bpm | likely sensor artefact if much above predicted |\n", r.ObservedHRMax)
	}
	if r.RHRLast30Avg > 0 {
		fmt.Fprintf(b, "| Resting HR (last 30d avg) | **%.0f bpm** | |\n", r.RHRLast30Avg)
		fmt.Fprintf(b, "| HR Reserve (Tanaka − RHR) | %.0f bpm | |\n", r.HRR)
		fmt.Fprintf(b, "| Karvonen 60%% — moderate target | **%.0f bpm** | aerobic base |\n", r.Karvonen60)
		fmt.Fprintf(b, "| Karvonen 80%% — vigorous target | **%.0f bpm** | threshold work |\n", r.Karvonen80)
	}
	b.WriteString("\n")

	if r.RHRPlacement != "" {
		fmt.Fprintf(b, "**RHR placement (%s, age %d): %s** (last-30d avg %.0f bpm).\n\n",
			sexLong(r.Demographics.Sex), r.Demographics.Age, r.RHRPlacement, r.RHRLast30Avg)
	}
	if r.VO2MaxPlacement != "" {
		fmt.Fprintf(b, "**VO2 max placement (%s, age %d): %s** (latest %.1f mL/kg/min on %s).\n\n",
			sexLong(r.Demographics.Sex), r.Demographics.Age, r.VO2MaxPlacement, r.VO2MaxLatest, r.VO2MaxLatestDate)
	}

	if r.HRZonesAllTime.N > 0 {
		b.WriteString("### HR zone histogram\n\n")
		b.WriteString("| Source | n | Below Z1 | Z1 (50–60%) | Z2 (60–70%) | Z3 (70–80%) | Z4 (80–90%) | Z5 (≥90%) |\n")
		b.WriteString("|---|---|---|---|---|---|---|---|\n")
		fmt.Fprintf(b, "| All HR samples | %d | %.1f%% | %.1f%% | %.1f%% | %.1f%% | %.1f%% | %.1f%% |\n",
			r.HRZonesAllTime.N, r.HRZonesAllTime.BelowZ1, r.HRZonesAllTime.Z1, r.HRZonesAllTime.Z2,
			r.HRZonesAllTime.Z3, r.HRZonesAllTime.Z4, r.HRZonesAllTime.Z5)
		if r.HRZonesWorkout.N > 0 {
			fmt.Fprintf(b, "| Workout sessions (avg HR) | %d | %.1f%% | %.1f%% | %.1f%% | %.1f%% | %.1f%% | %.1f%% |\n",
				r.HRZonesWorkout.N, r.HRZonesWorkout.BelowZ1, r.HRZonesWorkout.Z1, r.HRZonesWorkout.Z2,
				r.HRZonesWorkout.Z3, r.HRZonesWorkout.Z4, r.HRZonesWorkout.Z5)
		}
		b.WriteString("\n")
	}

	renderWindowStatTable(b, "Resting HR (bpm)", r.RHR, "%.1f")
	renderWindowStatTable(b, "HRV SDNN (ms)", r.HRV, "%.1f")
	renderWindowStatTable(b, "VO2 max (mL/kg/min)", r.VO2Max, "%.2f")
	renderWindowStatTable(b, "Walking HR avg (bpm)", r.WHRA, "%.1f")
	renderWindowStatTable(b, "BP systolic (mmHg)", r.BPSys, "%.0f")
	renderWindowStatTable(b, "BP diastolic (mmHg)", r.BPDia, "%.0f")
}

func renderBody(b *strings.Builder, r Report) {
	b.WriteString("## Body composition\n\n")
	if r.BMI > 0 {
		b.WriteString("| | Value | Category |\n|---|---|---|\n")
		fmt.Fprintf(b, "| BMI (%.1f / %.3f²) | **%.1f** | %s |\n",
			r.Demographics.WeightKG, r.Demographics.HeightCM/100, r.BMI, r.BMICategory)
		if r.BMR > 0 {
			fmt.Fprintf(b, "| BMR (Mifflin-St Jeor) | **%.0f kcal/day** | |\n", r.BMR)
		}
		if r.BasalKcalAvg30d > 0 {
			pct := 0.0
			if r.BMR > 0 {
				pct = 100 * (r.BasalKcalAvg30d - r.BMR) / r.BMR
			}
			fmt.Fprintf(b, "| Apple basal (last 30d, kJ→kcal) | %.0f kcal/day | %+.1f%% vs BMR |\n", r.BasalKcalAvg30d, pct)
		}
		if r.TDEELow > 0 {
			fmt.Fprintf(b, "| TDEE — sedentary | %.0f kcal/day | factor 1.2 |\n", r.TDEELow)
			fmt.Fprintf(b, "| TDEE — light | **%.0f kcal/day** | factor 1.375 |\n", r.TDEEMid)
			fmt.Fprintf(b, "| TDEE — moderate | %.0f kcal/day | factor 1.55 |\n", r.TDEEHigh)
		}
		b.WriteString("\n")
	}
	renderWindowStatTable(b, "Weight (kg)", r.Weight, "%.1f")
}

func renderActivity(b *strings.Builder, r Report) {
	b.WriteString("## Activity\n\n")
	if len(r.Activity) > 0 {
		b.WriteString("| Window | Days | Steps/day | km/day | Active kcal | Basal kcal | Stand min | Exercise min |\n")
		b.WriteString("|---|---|---|---|---|---|---|---|\n")
		for _, a := range r.Activity {
			fmt.Fprintf(b, "| %s | %d | %.0f | %.1f | %.0f | %.0f | %.0f | %.1f |\n",
				a.Window, a.Days, a.DailySteps, a.DailyKM,
				a.DailyActiveKcal, a.DailyBasalKcal, a.DailyStandMin, a.DailyExerciseMin)
		}
		b.WriteString("\n")
	}
	if r.StepBuckets.TotalDays > 0 {
		fmt.Fprintf(b, "Step-day buckets last 90d (n=%d): **<2k: %d · 2–5k: %d · 5–10k: %d · ≥10k: %d**.\n\n",
			r.StepBuckets.TotalDays,
			r.StepBuckets.Below2k, r.StepBuckets.Mid2_5k, r.StepBuckets.Mid5_10k, r.StepBuckets.Above10k)
	}
	if len(r.StepsByYear) > 1 {
		b.WriteString("**Steps by year**:\n\n")
		b.WriteString("| Year | Days | Daily avg |\n|---|---|---|\n")
		for _, y := range r.StepsByYear {
			fmt.Fprintf(b, "| %s | %d | %.0f |\n", y.Year, y.Days, y.DailyAvg)
		}
		b.WriteString("\n")
	}
}

func renderWorkouts(b *strings.Builder, r Report) {
	if r.WorkoutsTotalCount == 0 {
		return
	}
	b.WriteString("## Workouts\n\n")
	fmt.Fprintf(b, "**All-time: %d sessions, %.1f hours.**\n\n", r.WorkoutsTotalCount, r.WorkoutsTotalHours)
	if len(r.WorkoutsByType) > 0 {
		b.WriteString("| Type | Count | Total min |\n|---|---|---|\n")
		for _, a := range r.WorkoutsByType {
			fmt.Fprintf(b, "| %s | %d | %.0f |\n", a.Type, a.Count, a.TotalMin)
		}
		b.WriteString("\n")
	}
	if r.WorkoutsLast90N > 0 {
		fmt.Fprintf(b, "**Last 90d: %d sessions, %.0f min total** (%.1f/wk).\n\n",
			r.WorkoutsLast90N, r.WorkoutsLast90Min, float64(r.WorkoutsLast90N)/12.86)
		if len(r.WorkoutsLast90) > 0 {
			b.WriteString("| Type | Count | Total min |\n|---|---|---|\n")
			for _, a := range r.WorkoutsLast90 {
				fmt.Fprintf(b, "| %s | %d | %.0f |\n", a.Type, a.Count, a.TotalMin)
			}
			b.WriteString("\n")
		}
	}
	if r.WorkoutHRStats.N > 0 || r.WorkoutKMStats.N > 0 || r.WorkoutKcalStats.N > 0 {
		b.WriteString("**Per-session aggregates** (from workout statistics):\n\n")
		if r.WorkoutHRStats.N > 0 {
			fmt.Fprintf(b, "- HR avg: n=%d  avg=%.0f bpm  p90=%.0f  max=%.0f\n",
				r.WorkoutHRStats.N, r.WorkoutHRStats.Avg, r.WorkoutHRStats.P90, r.WorkoutHRStats.Max)
		}
		if r.WorkoutKMStats.N > 0 {
			fmt.Fprintf(b, "- Distance: n=%d  avg=%.2f km  p90=%.2f  max=%.2f\n",
				r.WorkoutKMStats.N, r.WorkoutKMStats.Avg, r.WorkoutKMStats.P90, r.WorkoutKMStats.Max)
		}
		if r.WorkoutKcalStats.N > 0 {
			fmt.Fprintf(b, "- Active kcal: n=%d  avg=%.0f  p90=%.0f  max=%.0f\n",
				r.WorkoutKcalStats.N, r.WorkoutKcalStats.Avg, r.WorkoutKcalStats.P90, r.WorkoutKcalStats.Max)
		}
		b.WriteString("\n")
	}
}

func renderSleep(b *strings.Builder, r Report) {
	if len(r.Sleep) == 0 {
		return
	}
	hasData := false
	for _, s := range r.Sleep {
		if s.Nights > 0 {
			hasData = true
			break
		}
	}
	if !hasData {
		return
	}
	b.WriteString("## Sleep\n\n")
	b.WriteString("| Window | Nights | Avg h | Range | Core | Deep | REM | Awake |\n")
	b.WriteString("|---|---|---|---|---|---|---|---|\n")
	for _, s := range r.Sleep {
		if s.Nights == 0 {
			continue
		}
		fmt.Fprintf(b, "| %s | %d | %.2f | %.1f–%.1f h | %.0f%% | %.0f%% | %.0f%% | %.0f%% |\n",
			s.Window, s.Nights, s.AvgHours, s.MinHours, s.MaxHours,
			s.CorePct, s.DeepPct, s.REMPct, s.AwakePct)
	}
	b.WriteString("\n")
}

func renderOther(b *strings.Builder, r Report) {
	b.WriteString("## Other\n\n")
	b.WriteString("| Metric | Value |\n|---|---|\n")
	if r.SpO2 != nil {
		all := r.SpO2[0].Stat
		if all.N > 0 {
			fmt.Fprintf(b, "| SpO2 | n=%d  avg=**%.1f%%**  min=%.1f%%  | <95%%: %d  <90%%: %d  <85%%: %d |\n",
				all.N, all.Avg, all.Min, r.SpO2Below95, r.SpO2Below90, r.SpO2Below85)
		}
	}
	if r.Resp != nil {
		all := r.Resp[0].Stat
		if all.N > 0 {
			fmt.Fprintf(b, "| Respiratory rate | avg %.1f br/min (range %.1f–%.1f) |\n",
				all.Avg, all.Min, all.Max)
		}
	}
	if r.AudioEnv != nil {
		all := r.AudioEnv[0].Stat
		if all.N > 0 {
			fmt.Fprintf(b, "| Environmental audio ≥85 dB events | %d (all-time) |\n", r.AudioEnvAbove85)
		}
	}
	if r.AudioHP != nil {
		all := r.AudioHP[0].Stat
		if all.N > 0 {
			fmt.Fprintf(b, "| **Headphone audio ≥85 dB events** | **%d** (all-time, max %.1f dB) |\n",
				r.AudioHPAbove85, all.Max)
		}
	}
	b.WriteString("\n")
}

func renderTrends(b *strings.Builder, r Report) {
	b.WriteString("## Trends (last 90d vs prior 90d)\n\n")
	wrote := false
	if r.RHRTrendRecentN > 0 && r.RHRTrendPriorN > 0 {
		delta := r.RHRTrendRecent90 - r.RHRTrendPrior90
		fmt.Fprintf(b, "- RHR: %.1f → %.1f bpm (**%+.1f**)\n", r.RHRTrendPrior90, r.RHRTrendRecent90, delta)
		wrote = true
	}
	if r.HRVTrendRecentN > 0 && r.HRVTrendPriorN > 0 {
		delta := r.HRVTrendRecent90 - r.HRVTrendPrior90
		fmt.Fprintf(b, "- HRV: %.1f → %.1f ms (**%+.1f**)\n", r.HRVTrendPrior90, r.HRVTrendRecent90, delta)
		wrote = true
	}
	if r.VO2MaxTrendOlderAvg > 0 && r.VO2MaxTrendNewerAvg > 0 {
		delta := r.VO2MaxTrendNewerAvg - r.VO2MaxTrendOlderAvg
		fmt.Fprintf(b, "- VO2 max (older half → newer half of all readings): %.2f → %.2f (**%+.2f**)\n",
			r.VO2MaxTrendOlderAvg, r.VO2MaxTrendNewerAvg, delta)
		wrote = true
	}
	if !wrote {
		b.WriteString("- Not enough data in both windows yet.\n")
	}
	b.WriteString("\n")
}

func renderCaveats(b *strings.Builder, r Report) {
	b.WriteString("## Caveats\n\n")
	b.WriteString("- Sensor noise: HR max above the predicted max is almost always an artefact. Use p99 for planning.\n")
	b.WriteString("- Apple stores active energy in Cal (kcal) but basal energy in kJ — basal in this report has been converted to kcal at 4.184 kJ/kcal.\n")
	b.WriteString("- Single low-n metrics (BMI, weight, BP, VO2 max) are suggestive, not definitive.\n")
	b.WriteString("- Descriptive, not diagnostic. Anything surprising is a question for a clinician, not a conclusion.\n")
}

func renderWindowStatTable(b *strings.Builder, label string, ws []WindowStat, fmtSpec string) {
	if len(ws) == 0 {
		return
	}
	hasAny := false
	for _, w := range ws {
		if w.Stat.N > 0 {
			hasAny = true
			break
		}
	}
	if !hasAny {
		return
	}
	fmt.Fprintf(b, "**%s** by window:\n\n", label)
	b.WriteString("| Window | n | avg | min | max |\n|---|---|---|---|---|\n")
	rowFmt := "| %s | %d | " + fmtSpec + " | " + fmtSpec + " | " + fmtSpec + " |\n"
	for _, w := range ws {
		if w.Stat.N == 0 {
			fmt.Fprintf(b, "| %s | 0 | – | – | – |\n", w.Window)
			continue
		}
		fmt.Fprintf(b, rowFmt, w.Window, w.Stat.N, w.Stat.Avg, w.Stat.Min, w.Stat.Max)
	}
	b.WriteString("\n")
}

func sexLong(s string) string {
	switch s {
	case "M", "m":
		return "M"
	case "F", "f":
		return "F"
	}
	return s
}
