package leetcode

func dayOfTheWeek(day int, month int, year int) string {
	week := []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	months := [12]int{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	isLeap := func(y int) bool {
		return (y%4 == 0 && y%100 != 0) || (y%400 == 0)
	}
	days := 0
	for i := 1971; i < year; i++ {
		if isLeap(i) {
			day += 366
			continue
		}
		day += 365
	}
	// 1, 2, 3
	for i := 1; i < month; i++ {
		days += months[i-1]
	}
	if month > 2 && isLeap(year) {
		// 29
		days++
	}
	days += day - 1

	return week[(5+days)%7]
}
