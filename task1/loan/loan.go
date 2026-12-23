package loan

import "fmt"

const MaxDays, GraceDays, LowRateUntil = 30, 3, 10
const RateLow, RateHigh, MaxFee = 100, 200, 3000

func ValidatePeriod(days int) (bool, string) {
	if days < 1 {
		return false, "a loan must last at least 1 day"
	}
	if days > MaxDays {
		return false, fmt.Sprintf("the maximum is %d days", MaxDays)
	}
	return true, ""
}

func LateFee(daysLate int) int {
	fee := 0
	for day := GraceDays + 1; day <= daysLate && fee < MaxFee; day++ {
		if day <= LowRateUntil {
			fee += RateLow
		} else {
			fee += RateHigh
		}
	}
	return min(fee, MaxFee)
}