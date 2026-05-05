package healthanalyze

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"health/internal/applehealth"
)

// Build turns the events accumulated by an AnalyzerSink into a Report.
//
// "now" anchors the time-window calculations. In production it is the
// current local date; in tests it is fixed so windowed numbers are stable.
func Build(sink *AnalyzerSink, demo Demographics, now time.Time) Report {
	r := Report{
		Demographics: demo,
		Today:        now.Format("2006-01-02"),
		GeneratedOn:  now.Format("2006-01-02 15:04 -0700"),
	}

	w7 := now.AddDate(0, 0, -7).Format("2006-01-02")
	w30 := now.AddDate(0, 0, -30).Format("2006-01-02")
	w90 := now.AddDate(0, 0, -90).Format("2006-01-02")
	w180 := now.AddDate(0, 0, -180).Format("2006-01-02")
	w365 := now.AddDate(0, 0, -365).Format("2006-01-02")

	r.DataStart, r.DataEnd = scanDateRange(sink)

	// Predicted max HR
	r.FoxMax = float64(220 - demo.Age)
	r.TanakaMax = 208.0 - 0.7*float64(demo.Age)

	// Per-metric scalar windows
	r.RHR = windowStats(sink.RHR, w7, w30, w90, w365)
	r.HRV = windowStats(sink.HRV, w7, w30, w90, w365)
	r.VO2Max = windowStats(sink.VO2Max, w7, w30, w90, w365)
	r.WHRA = windowStats(sink.WHRA, w7, w30, w90, w365)
	r.Weight = windowStats(sink.Weight, w7, w30, w90, w365)
	r.BPSys = windowStats(sink.BPSys, w7, w30, w90, w365)
	r.BPDia = windowStats(sink.BPDia, w7, w30, w90, w365)
	r.Resp = windowStats(sink.Resp, w7, w30, w90, w365)
	r.AudioEnv = windowStats(sink.AudioEnv, w7, w30, w90, w365)
	r.AudioHP = windowStats(sink.AudioHP, w7, w30, w90, w365)

	// SpO2: store as 0-1 fraction; convert to %
	spo2Pct := make([]DateValue, len(sink.SpO2))
	for i, v := range sink.SpO2 {
		spo2Pct[i] = DateValue{Date: v.Date, Value: v.Value * 100}
	}
	r.SpO2 = windowStats(spo2Pct, w7, w30, w90, w365)
	for _, v := range spo2Pct {
		if v.Value < 95 {
			r.SpO2Below95++
		}
		if v.Value < 90 {
			r.SpO2Below90++
		}
		if v.Value < 85 {
			r.SpO2Below85++
		}
	}

	// HR planning numbers from observed + RHR
	rhr30 := windowAvg(sink.RHR, w30)
	r.RHRLast30Avg = rhr30
	r.HRR = r.TanakaMax - rhr30
	r.Karvonen60 = 0.60*r.HRR + rhr30
	r.Karvonen80 = 0.80*r.HRR + rhr30

	hrSorted := sortedValues(sink.HRAll)
	if len(hrSorted) > 0 {
		r.ObservedHRP99 = percentile(hrSorted, 0.99)
		r.ObservedHRMax = hrSorted[len(hrSorted)-1]
	}

	// HR zone histograms
	r.HRZonesAllTime = bucketZones(sink.HRAll, r.TanakaMax)
	r.HRZonesWorkout = bucketZones(sink.WorkoutHRAvg, r.TanakaMax)

	// Placement
	r.RHRPlacement = placeRHR(demo.Sex, demo.Age, rhr30)
	if len(sink.VO2Max) > 0 {
		latest := latestEntry(sink.VO2Max)
		r.VO2MaxLatest = latest.Value
		r.VO2MaxLatestDate = latest.Date
		earliest := earliestEntry(sink.VO2Max)
		r.VO2MaxEarliest = earliest.Value
		r.VO2MaxEarliestDate = earliest.Date
		r.VO2MaxPlacement = placeVO2(demo.Sex, demo.Age, latest.Value)
		// Trend: split chronologically into older/newer halves
		sorted := append([]DateValue(nil), sink.VO2Max...)
		sort.Slice(sorted, func(i, j int) bool { return sorted[i].Date < sorted[j].Date })
		half := len(sorted) / 2
		if half > 0 {
			var olderSum, newerSum float64
			for i := 0; i < half; i++ {
				olderSum += sorted[i].Value
			}
			for i := half; i < len(sorted); i++ {
				newerSum += sorted[i].Value
			}
			r.VO2MaxTrendOlderAvg = olderSum / float64(half)
			r.VO2MaxTrendNewerAvg = newerSum / float64(len(sorted)-half)
		}
	}

	// Trends: recent 90 vs prior 90
	r.RHRTrendRecent90, r.RHRTrendRecentN, r.RHRTrendPrior90, r.RHRTrendPriorN = trendSplit(sink.RHR, w90, w180)
	r.HRVTrendRecent90, r.HRVTrendRecentN, r.HRVTrendPrior90, r.HRVTrendPriorN = trendSplit(sink.HRV, w90, w180)

	// Body composition
	if demo.HeightCM > 0 && demo.WeightKG > 0 {
		hM := demo.HeightCM / 100
		r.BMI = demo.WeightKG / (hM * hM)
		r.BMICategory = bmiCategory(r.BMI)
	}
	if demo.HeightCM > 0 && demo.WeightKG > 0 && demo.Age > 0 {
		switch demo.Sex {
		case "M", "m":
			r.BMR = 10*demo.WeightKG + 6.25*demo.HeightCM - 5*float64(demo.Age) + 5
		default:
			r.BMR = 10*demo.WeightKG + 6.25*demo.HeightCM - 5*float64(demo.Age) - 161
		}
		r.TDEELow = r.BMR * 1.2
		r.TDEEMid = r.BMR * 1.375
		r.TDEEHigh = r.BMR * 1.55
	}

	// Latest weight + drift vs reported
	if le := latestEntry(sink.Weight); le.Date != "" {
		r.LatestWeight = le.Value
		r.LatestWeightDate = le.Date
		if demo.WeightKG > 0 {
			r.WeightDelta = demo.WeightKG - le.Value
		}
	}

	// Basal kJ → kcal (1 kcal ≈ 4.184 kJ); build daily totals first.
	basalDaily := dailySum(sink.BasalKjRec)
	r.BasalKcalAvg30d = windowDailyAvg(basalDaily, w30) / 4.184

	// Activity windows (from raw record streams aggregated per day)
	stepsDaily := dailySum(sink.StepsRecords)
	distanceDaily := dailySum(sink.DistanceRecords)
	activeDaily := dailySum(sink.ActiveKcalRec)
	standDaily := dailySum(sink.StandMinRec)
	exerciseDaily := dailyExercise(sink.Summaries)

	r.Activity = []ActivityWindow{
		buildActivityWindow("All-time", "", stepsDaily, distanceDaily, activeDaily, basalDaily, standDaily, exerciseDaily),
		buildActivityWindow("Last 365d", w365, stepsDaily, distanceDaily, activeDaily, basalDaily, standDaily, exerciseDaily),
		buildActivityWindow("Last 90d", w90, stepsDaily, distanceDaily, activeDaily, basalDaily, standDaily, exerciseDaily),
		buildActivityWindow("Last 30d", w30, stepsDaily, distanceDaily, activeDaily, basalDaily, standDaily, exerciseDaily),
		buildActivityWindow("Last 7d", w7, stepsDaily, distanceDaily, activeDaily, basalDaily, standDaily, exerciseDaily),
	}

	// Step buckets (last 90d)
	for d, v := range stepsDaily {
		if d < w90 {
			continue
		}
		r.StepBuckets.TotalDays++
		switch {
		case v < 2000:
			r.StepBuckets.Below2k++
		case v < 5000:
			r.StepBuckets.Mid2_5k++
		case v < 10000:
			r.StepBuckets.Mid5_10k++
		default:
			r.StepBuckets.Above10k++
		}
	}

	// Steps by year
	yearTotals := map[string]float64{}
	yearDays := map[string]int{}
	for d, v := range stepsDaily {
		if len(d) < 4 {
			continue
		}
		y := d[:4]
		yearTotals[y] += v
		yearDays[y]++
	}
	years := make([]string, 0, len(yearTotals))
	for y := range yearTotals {
		years = append(years, y)
	}
	sort.Strings(years)
	for _, y := range years {
		days := yearDays[y]
		if days == 0 {
			continue
		}
		r.StepsByYear = append(r.StepsByYear, YearStats{
			Year:     y,
			Days:     days,
			DailyAvg: yearTotals[y] / float64(days),
		})
	}

	// Workouts
	r.Sleep = sleepWindows(sink.SleepEntries, w7, w30, w90)

	r.WorkoutsTotalCount = len(sink.Workouts)
	for _, w := range sink.Workouts {
		dur := durationMinutes(w)
		r.WorkoutsTotalHours += dur / 60
	}

	byTypeAll := map[string]*WorkoutAgg{}
	byType90 := map[string]*WorkoutAgg{}
	for _, w := range sink.Workouts {
		dur := durationMinutes(w)
		d := dayOf(w.StartDate)

		t := strings.TrimPrefix(w.WorkoutActivityType, "HKWorkoutActivityType")
		if a, ok := byTypeAll[t]; ok {
			a.Count++
			a.TotalMin += dur
		} else {
			byTypeAll[t] = &WorkoutAgg{Type: t, Count: 1, TotalMin: dur}
		}

		if d >= w7 {
			r.WorkoutsLast7N++
		}
		if d >= w30 {
			r.WorkoutsLast30N++
			r.WorkoutsLast30Min += dur
		}
		if d >= w90 {
			r.WorkoutsLast90N++
			r.WorkoutsLast90Min += dur
			if a, ok := byType90[t]; ok {
				a.Count++
				a.TotalMin += dur
			} else {
				byType90[t] = &WorkoutAgg{Type: t, Count: 1, TotalMin: dur}
			}
		}
	}
	r.WorkoutsByType = sortedAggs(byTypeAll)
	r.WorkoutsLast90 = sortedAggs(byType90)

	r.WorkoutHRStats = scalarStat(valuesOnly(sink.WorkoutHRAvg))
	r.WorkoutKMStats = scalarStat(valuesOnly(sink.WorkoutKM))
	r.WorkoutKcalStats = scalarStat(valuesOnly(sink.WorkoutKcal))

	for _, v := range sink.AudioEnv {
		if v.Value >= 85 {
			r.AudioEnvAbove85++
		}
	}
	for _, v := range sink.AudioHP {
		if v.Value >= 85 {
			r.AudioHPAbove85++
		}
	}

	return r
}

func scanDateRange(s *AnalyzerSink) (string, string) {
	min, max := "", ""
	consider := func(d string) {
		if d == "" {
			return
		}
		if min == "" || d < min {
			min = d
		}
		if d > max {
			max = d
		}
	}
	for _, v := range s.HRAll {
		consider(v.Date)
	}
	for _, v := range s.StepsRecords {
		consider(v.Date)
	}
	return min, max
}

func valuesOnly(in []DateValue) []float64 {
	out := make([]float64, len(in))
	for i, v := range in {
		out[i] = v.Value
	}
	return out
}

func sortedValues(in []DateValue) []float64 {
	out := valuesOnly(in)
	sort.Float64s(out)
	return out
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(float64(len(sorted)) * p)
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	if idx < 0 {
		idx = 0
	}
	return sorted[idx]
}

func scalarStat(values []float64) ScalarStat {
	if len(values) == 0 {
		return ScalarStat{}
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	var sum float64
	for _, v := range sorted {
		sum += v
	}
	return ScalarStat{
		N:   len(sorted),
		Avg: sum / float64(len(sorted)),
		Min: sorted[0],
		Max: sorted[len(sorted)-1],
		P50: percentile(sorted, 0.50),
		P90: percentile(sorted, 0.90),
		P95: percentile(sorted, 0.95),
		P99: percentile(sorted, 0.99),
	}
}

func windowStats(in []DateValue, w7, w30, w90, w365 string) []WindowStat {
	bucket := func(start string) []float64 {
		var out []float64
		for _, v := range in {
			if start == "" || v.Date >= start {
				out = append(out, v.Value)
			}
		}
		return out
	}
	return []WindowStat{
		{"All-time", scalarStat(bucket(""))},
		{"Last 365d", scalarStat(bucket(w365))},
		{"Last 90d", scalarStat(bucket(w90))},
		{"Last 30d", scalarStat(bucket(w30))},
		{"Last 7d", scalarStat(bucket(w7))},
	}
}

func windowAvg(in []DateValue, start string) float64 {
	var sum float64
	var n int
	for _, v := range in {
		if v.Date >= start {
			sum += v.Value
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return sum / float64(n)
}

func windowDailyAvg(daily map[string]float64, start string) float64 {
	var sum float64
	var n int
	for d, v := range daily {
		if d >= start {
			sum += v
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return sum / float64(n)
}

// trendSplit returns (recentAvg, recentN, priorAvg, priorN) where "recent" is
// the values at or after `recent` and "prior" is between `prior` and `recent`.
func trendSplit(in []DateValue, recent, prior string) (float64, int, float64, int) {
	var rs, ps float64
	var rn, pn int
	for _, v := range in {
		if v.Date >= recent {
			rs += v.Value
			rn++
		} else if v.Date >= prior {
			ps += v.Value
			pn++
		}
	}
	rAvg := 0.0
	if rn > 0 {
		rAvg = rs / float64(rn)
	}
	pAvg := 0.0
	if pn > 0 {
		pAvg = ps / float64(pn)
	}
	return rAvg, rn, pAvg, pn
}

// latestEntry returns the most recent DateValue. On equal-date ties the
// later-emitted entry wins, which matches Apple's chronological export
// order — important when multiple readings share a date (e.g. several
// weight measurements on the same day) and only the final value is meant.
func latestEntry(in []DateValue) DateValue {
	var best DateValue
	for _, v := range in {
		if v.Date >= best.Date {
			best = v
		}
	}
	return best
}

func earliestEntry(in []DateValue) DateValue {
	if len(in) == 0 {
		return DateValue{}
	}
	best := in[0]
	for _, v := range in[1:] {
		if v.Date < best.Date {
			best = v
		}
	}
	return best
}

func bucketZones(in []DateValue, max float64) HRZones {
	var z HRZones
	if max <= 0 || len(in) == 0 {
		return z
	}
	var b0, b1, b2, b3, b4, b5 int
	for _, v := range in {
		pct := v.Value / max * 100
		switch {
		case pct < 50:
			b0++
		case pct < 60:
			b1++
		case pct < 70:
			b2++
		case pct < 80:
			b3++
		case pct < 90:
			b4++
		default:
			b5++
		}
	}
	n := b0 + b1 + b2 + b3 + b4 + b5
	if n == 0 {
		return z
	}
	z.N = n
	f := func(c int) float64 { return 100 * float64(c) / float64(n) }
	z.BelowZ1, z.Z1, z.Z2, z.Z3, z.Z4, z.Z5 = f(b0), f(b1), f(b2), f(b3), f(b4), f(b5)
	return z
}

func dailySum(in []DateValue) map[string]float64 {
	out := make(map[string]float64)
	for _, v := range in {
		if v.Date == "" {
			continue
		}
		out[v.Date] += v.Value
	}
	return out
}

func dailyExercise(summaries []applehealth.ActivitySummary) map[string]float64 {
	out := make(map[string]float64)
	for _, s := range summaries {
		v, _ := strconv.ParseFloat(s.AppleExerciseTime, 64)
		out[s.DateComponents] = v
	}
	return out
}

// buildActivityWindow averages each metric over the days it actually
// reported for, not over a unioned day set. Otherwise a day with steps but
// no Apple Watch (no basal/stand/exercise) would dilute the steps average.
func buildActivityWindow(name, start string, steps, dist, active, basal, stand, exercise map[string]float64) ActivityWindow {
	w := ActivityWindow{Window: name}
	dayKeys := map[string]struct{}{}
	collect := func(m map[string]float64) {
		for d := range m {
			if start != "" && d < start {
				continue
			}
			dayKeys[d] = struct{}{}
		}
	}
	collect(steps)
	collect(dist)
	collect(active)
	collect(basal)
	collect(stand)
	collect(exercise)

	w.Days = len(dayKeys)
	if w.Days == 0 {
		return w
	}

	avgPerOwnDays := func(m map[string]float64) (float64, int, float64) {
		var sum, mx float64
		var n int
		for d, v := range m {
			if start != "" && d < start {
				continue
			}
			sum += v
			n++
			if v > mx {
				mx = v
			}
		}
		if n == 0 {
			return 0, 0, 0
		}
		return sum / float64(n), n, mx
	}

	w.DailySteps, _, w.MaxDaySteps = avgPerOwnDays(steps)
	w.DailyKM, _, _ = avgPerOwnDays(dist)
	w.DailyActiveKcal, _, _ = avgPerOwnDays(active)
	avgBasal, _, _ := avgPerOwnDays(basal)
	w.DailyBasalKcal = avgBasal / 4.184
	w.DailyStandMin, _, _ = avgPerOwnDays(stand)
	exAvg, _, _ := avgPerOwnDays(exercise)
	w.DailyExerciseMin = exAvg

	// Zero-exercise days are counted only over days exercise actually reported.
	for d, v := range exercise {
		if start != "" && d < start {
			continue
		}
		if v == 0 {
			w.ZeroExerciseDays++
		}
	}
	return w
}

func sortedAggs(in map[string]*WorkoutAgg) []WorkoutAgg {
	out := make([]WorkoutAgg, 0, len(in))
	for _, v := range in {
		out = append(out, *v)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].TotalMin != out[j].TotalMin {
			return out[i].TotalMin > out[j].TotalMin
		}
		return out[i].Type < out[j].Type
	})
	return out
}

func durationMinutes(w applehealth.Workout) float64 {
	v, _ := strconv.ParseFloat(w.Duration, 64)
	switch strings.ToLower(w.DurationUnit) {
	case "min", "":
		return v
	case "s", "sec":
		return v / 60
	case "h", "hr":
		return v * 60
	}
	return v
}

// sleepWindows groups raw sleep entries into nights by the local date of
// the entry's end (the wake-up calendar day) and reports per-window stats.
//
// "Sleep duration" is the sum of AsleepCore + AsleepDeep + AsleepREM +
// AsleepUnspecified for that night. Nights with <30 min total are dropped
// (likely stray InBed / Awake records without a real sleep stretch).
func sleepWindows(entries []SleepEntry, w7, w30, w90 string) []SleepWindow {
	type stages struct{ core, deep, rem, awake, unspec float64 }
	per := map[string]*stages{}

	for _, e := range entries {
		st, errS := time.Parse("2006-01-02 15:04:05 -0700", e.Start)
		en, errE := time.Parse("2006-01-02 15:04:05 -0700", e.End)
		if errS != nil || errE != nil {
			continue
		}
		dur := en.Sub(st).Minutes()
		if dur <= 0 {
			continue
		}
		night := en.Format("2006-01-02")
		s, ok := per[night]
		if !ok {
			s = &stages{}
			per[night] = s
		}
		switch e.Stage {
		case "AsleepCore":
			s.core += dur
		case "AsleepDeep":
			s.deep += dur
		case "AsleepREM":
			s.rem += dur
		case "AsleepUnspecified":
			s.unspec += dur
		case "Awake":
			s.awake += dur
		}
	}

	stat := func(filter func(string) bool) SleepWindow {
		var nights int
		var sumH, mn, mx float64
		mn = 1e9
		var sumCore, sumDeep, sumREM, sumAwake float64
		for night, s := range per {
			if !filter(night) {
				continue
			}
			asleep := s.core + s.deep + s.rem + s.unspec
			if asleep < 30 {
				continue
			}
			h := asleep / 60
			nights++
			sumH += h
			if h < mn {
				mn = h
			}
			if h > mx {
				mx = h
			}
			sumCore += s.core
			sumDeep += s.deep
			sumREM += s.rem
			sumAwake += s.awake
		}
		if nights == 0 {
			return SleepWindow{}
		}
		stageTotal := sumCore + sumDeep + sumREM + sumAwake
		var corePct, deepPct, remPct, awakePct float64
		if stageTotal > 0 {
			corePct = 100 * sumCore / stageTotal
			deepPct = 100 * sumDeep / stageTotal
			remPct = 100 * sumREM / stageTotal
			awakePct = 100 * sumAwake / stageTotal
		}
		return SleepWindow{
			Nights: nights, AvgHours: sumH / float64(nights),
			MinHours: mn, MaxHours: mx,
			CorePct: corePct, DeepPct: deepPct, REMPct: remPct, AwakePct: awakePct,
		}
	}

	out := []SleepWindow{}
	for _, win := range []struct {
		name  string
		start string
	}{
		{"All-time", ""},
		{"Last 90d", w90},
		{"Last 30d", w30},
		{"Last 7d", w7},
	} {
		s := stat(func(d string) bool { return win.start == "" || d >= win.start })
		s.Window = win.name
		out = append(out, s)
	}
	return out
}
