package applehealth

type Record struct {
	Type          string `xml:"type,attr" json:"type"`
	Unit          string `xml:"unit,attr" json:"unit,omitempty"`
	Value         string `xml:"value,attr" json:"value,omitempty"`
	SourceName    string `xml:"sourceName,attr" json:"sourceName,omitempty"`
	SourceVersion string `xml:"sourceVersion,attr" json:"sourceVersion,omitempty"`
	Device        string `xml:"device,attr" json:"device,omitempty"`
	CreationDate  string `xml:"creationDate,attr" json:"creationDate,omitempty"`
	StartDate     string `xml:"startDate,attr" json:"startDate,omitempty"`
	EndDate       string `xml:"endDate,attr" json:"endDate,omitempty"`
}

type Workout struct {
	WorkoutActivityType   string `xml:"workoutActivityType,attr" json:"workoutActivityType"`
	Duration              string `xml:"duration,attr" json:"duration,omitempty"`
	DurationUnit          string `xml:"durationUnit,attr" json:"durationUnit,omitempty"`
	TotalDistance         string `xml:"totalDistance,attr" json:"totalDistance,omitempty"`
	TotalDistanceUnit     string `xml:"totalDistanceUnit,attr" json:"totalDistanceUnit,omitempty"`
	TotalEnergyBurned     string `xml:"totalEnergyBurned,attr" json:"totalEnergyBurned,omitempty"`
	TotalEnergyBurnedUnit string `xml:"totalEnergyBurnedUnit,attr" json:"totalEnergyBurnedUnit,omitempty"`
	SourceName            string `xml:"sourceName,attr" json:"sourceName,omitempty"`
	SourceVersion         string `xml:"sourceVersion,attr" json:"sourceVersion,omitempty"`
	Device                string `xml:"device,attr" json:"device,omitempty"`
	CreationDate          string `xml:"creationDate,attr" json:"creationDate,omitempty"`
	StartDate             string `xml:"startDate,attr" json:"startDate,omitempty"`
	EndDate               string `xml:"endDate,attr" json:"endDate,omitempty"`
}

type WorkoutStatistic struct {
	Type      string `xml:"type,attr" json:"type"`
	StartDate string `xml:"startDate,attr" json:"startDate,omitempty"`
	EndDate   string `xml:"endDate,attr" json:"endDate,omitempty"`
	Average   string `xml:"average,attr" json:"average,omitempty"`
	Minimum   string `xml:"minimum,attr" json:"minimum,omitempty"`
	Maximum   string `xml:"maximum,attr" json:"maximum,omitempty"`
	Sum       string `xml:"sum,attr" json:"sum,omitempty"`
	Unit      string `xml:"unit,attr" json:"unit,omitempty"`
}

type MetadataEntry struct {
	Key   string `xml:"key,attr" json:"key"`
	Value string `xml:"value,attr" json:"value"`
}

type MetadataEvent struct {
	ParentKind      string `json:"parentKind"`
	ParentStartDate string `json:"parentStartDate"`
	ParentType      string `json:"parentType,omitempty"`
	Key             string `json:"key"`
	Value           string `json:"value"`
}

type WorkoutStatisticEvent struct {
	WorkoutStartDate    string `json:"workoutStartDate"`
	WorkoutActivityType string `json:"workoutActivityType"`
	WorkoutStatistic
}

type ActivitySummary struct {
	DateComponents         string `xml:"dateComponents,attr" json:"dateComponents,omitempty"`
	ActiveEnergyBurned     string `xml:"activeEnergyBurned,attr" json:"activeEnergyBurned,omitempty"`
	ActiveEnergyBurnedGoal string `xml:"activeEnergyBurnedGoal,attr" json:"activeEnergyBurnedGoal,omitempty"`
	ActiveEnergyBurnedUnit string `xml:"activeEnergyBurnedUnit,attr" json:"activeEnergyBurnedUnit,omitempty"`
	AppleMoveTime          string `xml:"appleMoveTime,attr" json:"appleMoveTime,omitempty"`
	AppleMoveTimeGoal      string `xml:"appleMoveTimeGoal,attr" json:"appleMoveTimeGoal,omitempty"`
	AppleExerciseTime      string `xml:"appleExerciseTime,attr" json:"appleExerciseTime,omitempty"`
	AppleExerciseTimeGoal  string `xml:"appleExerciseTimeGoal,attr" json:"appleExerciseTimeGoal,omitempty"`
	AppleStandHours        string `xml:"appleStandHours,attr" json:"appleStandHours,omitempty"`
	AppleStandHoursGoal    string `xml:"appleStandHoursGoal,attr" json:"appleStandHoursGoal,omitempty"`
}
