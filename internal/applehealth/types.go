package applehealth

type Record struct {
	Type          string `xml:"type,attr" json:"type"`
	SourceName    string `xml:"sourceName,attr" json:"sourceName,omitempty"`
	SourceVersion string `xml:"sourceVersion,attr" json:"sourceVersion,omitempty"`
	Unit          string `xml:"unit,attr" json:"unit,omitempty"`
	CreationDate  string `xml:"creationDate,attr" json:"creationDate,omitempty"`
	StartDate     string `xml:"startDate,attr" json:"startDate,omitempty"`
	EndDate       string `xml:"endDate,attr" json:"endDate,omitempty"`
	Value         string `xml:"value,attr" json:"value,omitempty"`
}

type Workout struct {
	WorkoutActivityType string `xml:"workoutActivityType,attr" json:"workoutActivityType"`
	Duration            string `xml:"duration,attr" json:"duration,omitempty"`
	DurationUnit        string `xml:"durationUnit,attr" json:"durationUnit,omitempty"`
	SourceName          string `xml:"sourceName,attr" json:"sourceName,omitempty"`
	SourceVersion       string `xml:"sourceVersion,attr" json:"sourceVersion,omitempty"`
	CreationDate        string `xml:"creationDate,attr" json:"creationDate,omitempty"`
	StartDate           string `xml:"startDate,attr" json:"startDate,omitempty"`
	EndDate             string `xml:"endDate,attr" json:"endDate,omitempty"`
}

type ActivitySummary struct {
	DateComponents         string `xml:"dateComponents,attr" json:"dateComponents,omitempty"`
	ActiveEnergyBurned     string `xml:"activeEnergyBurned,attr" json:"activeEnergyBurned,omitempty"`
	ActiveEnergyBurnedGoal string `xml:"activeEnergyBurnedGoal,attr" json:"activeEnergyBurnedGoal,omitempty"`
}
