package healthanalyze

import (
	"context"
	"strconv"
	"strings"

	"health/internal/applehealth"
)

// AnalyzerSink implements applehealth.Sink and accumulates the parsed events
// in memory so an aggregate Report can be built at the end of the stream.
//
// Memory usage is bounded by record counts. The dominant slice is HRAll
// (one entry per HR sample, ~250k for a multi-year export ≈ 6 MB), which is
// kept in full so the aggregator can compute percentiles.
type AnalyzerSink struct {
	RHR        []DateValue
	HRV        []DateValue
	VO2Max     []DateValue
	WHRA       []DateValue
	Weight     []DateValue
	Height     []DateValue
	BodyFat    []DateValue
	BPSys      []DateValue
	BPDia      []DateValue
	Resp       []DateValue
	AudioEnv   []DateValue
	AudioHP    []DateValue
	SpO2       []DateValue
	HRAll      []DateValue

	StepsRecords    []DateValue
	DistanceRecords []DateValue
	ActiveKcalRec   []DateValue
	BasalKjRec      []DateValue
	StandMinRec     []DateValue

	Summaries []applehealth.ActivitySummary

	Workouts []applehealth.Workout

	WorkoutHRAvg  []DateValue
	WorkoutKM     []DateValue
	WorkoutKcal   []DateValue

	SleepEntries []SleepEntry
}

type SleepEntry struct {
	Start string
	End   string
	Stage string
}

func NewAnalyzerSink() *AnalyzerSink { return &AnalyzerSink{} }

func dayOf(s string) string {
	if len(s) >= 10 {
		return s[:10]
	}
	return s
}

func parseFloat(s string) (float64, bool) {
	if s == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

func (s *AnalyzerSink) EmitRecord(ctx context.Context, r applehealth.Record) error {
	v, ok := parseFloat(r.Value)
	d := dayOf(r.StartDate)

	switch r.Type {
	case "HKQuantityTypeIdentifierHeartRate":
		if ok {
			s.HRAll = append(s.HRAll, DateValue{Date: d, Value: v})
		}
	case "HKQuantityTypeIdentifierRestingHeartRate":
		if ok {
			s.RHR = append(s.RHR, DateValue{Date: d, Value: v})
		}
	case "HKQuantityTypeIdentifierWalkingHeartRateAverage":
		if ok {
			s.WHRA = append(s.WHRA, DateValue{Date: d, Value: v})
		}
	case "HKQuantityTypeIdentifierHeartRateVariabilitySDNN":
		if ok {
			s.HRV = append(s.HRV, DateValue{Date: d, Value: v})
		}
	case "HKQuantityTypeIdentifierVO2Max":
		if ok {
			s.VO2Max = append(s.VO2Max, DateValue{Date: d, Value: v})
		}
	case "HKQuantityTypeIdentifierStepCount":
		if ok {
			s.StepsRecords = append(s.StepsRecords, DateValue{Date: d, Value: v})
		}
	case "HKQuantityTypeIdentifierDistanceWalkingRunning":
		if ok {
			s.DistanceRecords = append(s.DistanceRecords, DateValue{Date: d, Value: v})
		}
	case "HKCategoryTypeIdentifierSleepAnalysis":
		stage := strings.TrimPrefix(r.Value, "HKCategoryValueSleepAnalysis")
		s.SleepEntries = append(s.SleepEntries, SleepEntry{
			Start: r.StartDate, End: r.EndDate, Stage: stage,
		})
	case "HKQuantityTypeIdentifierBodyMass":
		if ok {
			s.Weight = append(s.Weight, DateValue{Date: d, Value: v})
		}
	case "HKQuantityTypeIdentifierHeight":
		if ok {
			s.Height = append(s.Height, DateValue{Date: d, Value: v})
		}
	case "HKQuantityTypeIdentifierBodyFatPercentage":
		if ok {
			s.BodyFat = append(s.BodyFat, DateValue{Date: d, Value: v})
		}
	case "HKQuantityTypeIdentifierBloodPressureSystolic":
		if ok {
			s.BPSys = append(s.BPSys, DateValue{Date: d, Value: v})
		}
	case "HKQuantityTypeIdentifierBloodPressureDiastolic":
		if ok {
			s.BPDia = append(s.BPDia, DateValue{Date: d, Value: v})
		}
	case "HKQuantityTypeIdentifierAppleStandTime":
		if ok {
			s.StandMinRec = append(s.StandMinRec, DateValue{Date: d, Value: v})
		}
	case "HKQuantityTypeIdentifierRespiratoryRate":
		if ok {
			s.Resp = append(s.Resp, DateValue{Date: d, Value: v})
		}
	case "HKQuantityTypeIdentifierEnvironmentalAudioExposure":
		if ok {
			s.AudioEnv = append(s.AudioEnv, DateValue{Date: d, Value: v})
		}
	case "HKQuantityTypeIdentifierHeadphoneAudioExposure":
		if ok {
			s.AudioHP = append(s.AudioHP, DateValue{Date: d, Value: v})
		}
	case "HKQuantityTypeIdentifierOxygenSaturation":
		if ok {
			s.SpO2 = append(s.SpO2, DateValue{Date: d, Value: v})
		}
	case "HKQuantityTypeIdentifierActiveEnergyBurned":
		if ok {
			s.ActiveKcalRec = append(s.ActiveKcalRec, DateValue{Date: d, Value: v})
		}
	case "HKQuantityTypeIdentifierBasalEnergyBurned":
		if ok {
			s.BasalKjRec = append(s.BasalKjRec, DateValue{Date: d, Value: v})
		}
	}
	return nil
}

func (s *AnalyzerSink) EmitWorkout(ctx context.Context, w applehealth.Workout) error {
	s.Workouts = append(s.Workouts, w)
	return nil
}

func (s *AnalyzerSink) EmitActivitySummary(ctx context.Context, a applehealth.ActivitySummary) error {
	s.Summaries = append(s.Summaries, a)
	return nil
}

func (s *AnalyzerSink) EmitMetadata(ctx context.Context, m applehealth.MetadataEvent) error {
	return nil
}

func (s *AnalyzerSink) EmitWorkoutStatistic(ctx context.Context, w applehealth.WorkoutStatisticEvent) error {
	d := dayOf(w.WorkoutStartDate)
	switch w.Type {
	case "HKQuantityTypeIdentifierHeartRate":
		if v, ok := parseFloat(w.Average); ok {
			s.WorkoutHRAvg = append(s.WorkoutHRAvg, DateValue{Date: d, Value: v})
		}
	case "HKQuantityTypeIdentifierDistanceWalkingRunning":
		if v, ok := parseFloat(w.Sum); ok {
			s.WorkoutKM = append(s.WorkoutKM, DateValue{Date: d, Value: v})
		}
	case "HKQuantityTypeIdentifierActiveEnergyBurned":
		if v, ok := parseFloat(w.Sum); ok {
			s.WorkoutKcal = append(s.WorkoutKcal, DateValue{Date: d, Value: v})
		}
	}
	return nil
}

func (s *AnalyzerSink) Close() error { return nil }
