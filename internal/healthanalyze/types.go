package healthanalyze

type Demographics struct {
	Age      int
	Sex      string
	HeightCM float64
	WeightKG float64
}

type Window struct {
	Name  string
	Start string
}

type ScalarStat struct {
	N   int
	Avg float64
	Min float64
	Max float64
	P50 float64
	P90 float64
	P95 float64
	P99 float64
}

type WindowStat struct {
	Window string
	Stat   ScalarStat
}

type DateValue struct {
	Date  string
	Value float64
}

type WorkoutAgg struct {
	Type     string
	Count    int
	TotalMin float64
}

type ActivityWindow struct {
	Window           string
	Days             int
	DailySteps       float64
	DailyKM          float64
	DailyActiveKcal  float64
	DailyBasalKcal   float64
	DailyStandMin    float64
	DailyExerciseMin float64
	MaxDaySteps      float64
	ZeroExerciseDays int
}

type SleepWindow struct {
	Window   string
	Nights   int
	AvgHours float64
	MinHours float64
	MaxHours float64
	CorePct  float64
	DeepPct  float64
	REMPct   float64
	AwakePct float64
}

type StepBuckets struct {
	Below2k  int
	Mid2_5k  int
	Mid5_10k int
	Above10k int
	TotalDays int
}

type YearStats struct {
	Year     string
	Days     int
	DailyAvg float64
}

type HRZones struct {
	BelowZ1 float64
	Z1      float64
	Z2      float64
	Z3      float64
	Z4      float64
	Z5      float64
	N       int
}

type Report struct {
	GeneratedOn   string
	Demographics  Demographics
	DataStart     string
	DataEnd       string
	Today         string

	TanakaMax       float64
	FoxMax          float64
	ObservedHRP99   float64
	ObservedHRMax   float64
	RHRLast30Avg    float64
	HRR             float64
	Karvonen60      float64
	Karvonen80      float64
	RHRPlacement    string
	VO2MaxPlacement string

	RHR       []WindowStat
	HRV       []WindowStat
	VO2Max    []WindowStat
	WHRA      []WindowStat
	Weight    []WindowStat
	BPSys     []WindowStat
	BPDia     []WindowStat
	Resp      []WindowStat
	AudioEnv  []WindowStat
	AudioHP   []WindowStat
	SpO2      []WindowStat

	RHRTrendRecent90    float64
	RHRTrendPrior90     float64
	RHRTrendRecentN     int
	RHRTrendPriorN      int
	HRVTrendRecent90    float64
	HRVTrendPrior90     float64
	HRVTrendRecentN     int
	HRVTrendPriorN      int
	VO2MaxTrendOlderAvg float64
	VO2MaxTrendNewerAvg float64
	VO2MaxLatest        float64
	VO2MaxLatestDate    string
	VO2MaxEarliest      float64
	VO2MaxEarliestDate  string

	HRZonesAllTime HRZones
	HRZonesWorkout HRZones

	BMI         float64
	BMICategory string
	BMR         float64
	BasalKcalAvg30d float64
	TDEELow     float64
	TDEEMid     float64
	TDEEHigh    float64

	LatestWeight     float64
	LatestWeightDate string
	WeightDelta      float64
	WeightDeltaNote  string

	Activity     []ActivityWindow
	StepBuckets  StepBuckets
	StepsByYear  []YearStats

	Sleep []SleepWindow

	WorkoutsTotalCount int
	WorkoutsTotalHours float64
	WorkoutsByType     []WorkoutAgg
	WorkoutsLast90     []WorkoutAgg
	WorkoutsLast30Min  float64
	WorkoutsLast90Min  float64
	WorkoutsLast90N    int
	WorkoutsLast30N    int
	WorkoutsLast7N     int
	WorkoutHRStats     ScalarStat
	WorkoutKMStats     ScalarStat
	WorkoutKcalStats   ScalarStat

	SpO2Below95 int
	SpO2Below90 int
	SpO2Below85 int

	AudioEnvAbove85 int
	AudioHPAbove85  int
}
