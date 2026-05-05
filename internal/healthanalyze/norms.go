package healthanalyze

type rhrBand struct {
	Lo, Hi float64
	Label  string
}

// RHR norms (cardiology consensus, beats/min). Bands are inclusive [Lo, Hi].
// Lookup is by sex+age bucket; falls through bands top→bottom.
var rhrBandsM18_25 = []rhrBand{
	{49, 55, "Athlete"}, {56, 61, "Excellent"}, {62, 65, "Good"},
	{66, 69, "Above average"}, {70, 73, "Average"}, {74, 81, "Below average"},
	{82, 200, "Poor"},
}
var rhrBandsM26_35 = []rhrBand{
	{49, 54, "Athlete"}, {55, 61, "Excellent"}, {62, 65, "Good"},
	{66, 70, "Above average"}, {71, 74, "Average"}, {75, 81, "Below average"},
	{82, 200, "Poor"},
}
var rhrBandsM36_45 = []rhrBand{
	{50, 56, "Athlete"}, {57, 62, "Excellent"}, {63, 66, "Good"},
	{67, 70, "Above average"}, {71, 75, "Average"}, {76, 82, "Below average"},
	{83, 200, "Poor"},
}
var rhrBandsM46_55 = []rhrBand{
	{50, 57, "Athlete"}, {58, 63, "Excellent"}, {64, 67, "Good"},
	{68, 71, "Above average"}, {72, 76, "Average"}, {77, 83, "Below average"},
	{84, 200, "Poor"},
}
var rhrBandsM56_65 = []rhrBand{
	{51, 56, "Athlete"}, {57, 61, "Excellent"}, {62, 67, "Good"},
	{68, 71, "Above average"}, {72, 75, "Average"}, {76, 81, "Below average"},
	{82, 200, "Poor"},
}
var rhrBandsM65 = []rhrBand{
	{50, 55, "Athlete"}, {56, 61, "Excellent"}, {62, 65, "Good"},
	{66, 69, "Above average"}, {70, 73, "Average"}, {74, 79, "Below average"},
	{80, 200, "Poor"},
}
var rhrBandsF18_25 = []rhrBand{
	{54, 60, "Athlete"}, {61, 65, "Excellent"}, {66, 69, "Good"},
	{70, 73, "Above average"}, {74, 78, "Average"}, {79, 84, "Below average"},
	{85, 200, "Poor"},
}
var rhrBandsF26_35 = []rhrBand{
	{54, 59, "Athlete"}, {60, 64, "Excellent"}, {65, 68, "Good"},
	{69, 72, "Above average"}, {73, 76, "Average"}, {77, 82, "Below average"},
	{83, 200, "Poor"},
}
var rhrBandsF36_45 = []rhrBand{
	{54, 59, "Athlete"}, {60, 64, "Excellent"}, {65, 69, "Good"},
	{70, 73, "Above average"}, {74, 78, "Average"}, {79, 84, "Below average"},
	{85, 200, "Poor"},
}
var rhrBandsF46_55 = []rhrBand{
	{54, 60, "Athlete"}, {61, 65, "Excellent"}, {66, 69, "Good"},
	{70, 73, "Above average"}, {74, 77, "Average"}, {78, 83, "Below average"},
	{84, 200, "Poor"},
}
var rhrBandsF56_65 = []rhrBand{
	{54, 59, "Athlete"}, {60, 64, "Excellent"}, {65, 68, "Good"},
	{69, 73, "Above average"}, {74, 77, "Average"}, {78, 83, "Below average"},
	{84, 200, "Poor"},
}
var rhrBandsF65 = []rhrBand{
	{54, 59, "Athlete"}, {60, 64, "Excellent"}, {65, 68, "Good"},
	{69, 72, "Above average"}, {73, 76, "Average"}, {77, 84, "Below average"},
	{85, 200, "Poor"},
}

func rhrBandsFor(sex string, age int) []rhrBand {
	if sex == "M" || sex == "m" {
		switch {
		case age < 26:
			return rhrBandsM18_25
		case age < 36:
			return rhrBandsM26_35
		case age < 46:
			return rhrBandsM36_45
		case age < 56:
			return rhrBandsM46_55
		case age < 66:
			return rhrBandsM56_65
		default:
			return rhrBandsM65
		}
	}
	switch {
	case age < 26:
		return rhrBandsF18_25
	case age < 36:
		return rhrBandsF26_35
	case age < 46:
		return rhrBandsF36_45
	case age < 56:
		return rhrBandsF46_55
	case age < 66:
		return rhrBandsF56_65
	default:
		return rhrBandsF65
	}
}

func placeRHR(sex string, age int, rhr float64) string {
	if rhr <= 0 {
		return ""
	}
	for _, b := range rhrBandsFor(sex, age) {
		if rhr >= b.Lo && rhr <= b.Hi {
			return b.Label
		}
	}
	return ""
}

type vo2Band struct {
	Lo, Hi float64
	Label  string
}

// VO2max norms (Cooper Institute, mL/kg/min). Bands cover the typical
// adult range; "Poor" is the open low end and "Superior" the open high end.
var vo2BandsM20 = []vo2Band{
	{0, 37.99, "Poor"}, {38, 43.99, "Below average"}, {44, 50.99, "Average"},
	{51, 55.99, "Above average"}, {56, 61.99, "Excellent"}, {62, 999, "Superior"},
}
var vo2BandsM30 = []vo2Band{
	{0, 32.99, "Poor"}, {33, 38.99, "Below average"}, {39, 44.99, "Average"},
	{45, 50.99, "Above average"}, {51, 56.99, "Excellent"}, {57, 999, "Superior"},
}
var vo2BandsM40 = []vo2Band{
	{0, 29.99, "Poor"}, {30, 35.99, "Below average"}, {36, 41.99, "Average"},
	{42, 47.99, "Above average"}, {48, 53.99, "Excellent"}, {54, 999, "Superior"},
}
var vo2BandsM50 = []vo2Band{
	{0, 25.99, "Poor"}, {26, 31.99, "Below average"}, {32, 37.99, "Average"},
	{38, 43.99, "Above average"}, {44, 48.99, "Excellent"}, {49, 999, "Superior"},
}
var vo2BandsM60 = []vo2Band{
	{0, 21.99, "Poor"}, {22, 26.99, "Below average"}, {27, 32.99, "Average"},
	{33, 37.99, "Above average"}, {38, 42.99, "Excellent"}, {43, 999, "Superior"},
}
var vo2BandsF20 = []vo2Band{
	{0, 30.99, "Poor"}, {31, 34.99, "Below average"}, {35, 40.99, "Average"},
	{41, 45.99, "Above average"}, {46, 50.99, "Excellent"}, {51, 999, "Superior"},
}
var vo2BandsF30 = []vo2Band{
	{0, 27.99, "Poor"}, {28, 32.99, "Below average"}, {33, 37.99, "Average"},
	{38, 42.99, "Above average"}, {43, 47.99, "Excellent"}, {48, 999, "Superior"},
}
var vo2BandsF40 = []vo2Band{
	{0, 23.99, "Poor"}, {24, 28.99, "Below average"}, {29, 33.99, "Average"},
	{34, 38.99, "Above average"}, {39, 44.99, "Excellent"}, {45, 999, "Superior"},
}
var vo2BandsF50 = []vo2Band{
	{0, 20.99, "Poor"}, {21, 24.99, "Below average"}, {25, 28.99, "Average"},
	{29, 33.99, "Above average"}, {34, 38.99, "Excellent"}, {39, 999, "Superior"},
}
var vo2BandsF60 = []vo2Band{
	{0, 16.99, "Poor"}, {17, 20.99, "Below average"}, {21, 24.99, "Average"},
	{25, 29.99, "Above average"}, {30, 34.99, "Excellent"}, {35, 999, "Superior"},
}

func vo2BandsFor(sex string, age int) []vo2Band {
	if sex == "M" || sex == "m" {
		switch {
		case age < 30:
			return vo2BandsM20
		case age < 40:
			return vo2BandsM30
		case age < 50:
			return vo2BandsM40
		case age < 60:
			return vo2BandsM50
		default:
			return vo2BandsM60
		}
	}
	switch {
	case age < 30:
		return vo2BandsF20
	case age < 40:
		return vo2BandsF30
	case age < 50:
		return vo2BandsF40
	case age < 60:
		return vo2BandsF50
	default:
		return vo2BandsF60
	}
}

func placeVO2(sex string, age int, v float64) string {
	if v <= 0 {
		return ""
	}
	for _, b := range vo2BandsFor(sex, age) {
		if v >= b.Lo && v <= b.Hi {
			return b.Label
		}
	}
	return ""
}

func bmiCategory(bmi float64) string {
	switch {
	case bmi < 18.5:
		return "Underweight"
	case bmi < 25.0:
		return "Normal"
	case bmi < 30.0:
		return "Overweight"
	case bmi < 35.0:
		return "Obese class I"
	default:
		return "Obese class II+"
	}
}
