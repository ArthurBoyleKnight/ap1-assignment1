package main

import (
	"fmt"
	"io"

	"variant10/task1/loan"
)

func main() {
	total, valid, invalid, totalFees, maxFee := 0, 0, 0, 0, 0

	defer func() {
		fmt.Printf("Summary: %d loans, %d valid, %d invalid, total fees %d KZT, max fee %d KZT\n",
			total, valid, invalid, totalFees, maxFee)
	}()

	for {
		var period, kept int
		_, err := fmt.Scan(&period, &kept)
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Println("input error:", err)
			return
		}
		total++

		ok, reason := loan.ValidatePeriod(period)
		if !ok {
			invalid++
			fmt.Printf("#%d period=%d: invalid (%s)\n", total, period, reason)
			continue
		}
		valid++

		daysLate := kept - period
		fee := loan.LateFee(daysLate)
		totalFees += fee
		maxFee = max(maxFee, fee)

		if daysLate <= 0 {
			fmt.Printf("#%d period=%d kept=%d: on time, fee %d KZT\n", total, period, kept, fee)
		} else {
			fmt.Printf("#%d period=%d kept=%d: %d days late, fee %d KZT\n", total, period, kept, daysLate, fee)
		}
	}
}