package timewlib

import (
	"fmt"
	"testing"
	"time"
)

func TestNewInterval(t *testing.T) {
	interval := NewInterval(10, 00, 10, 30)
	if interval.StartHour() != 10 {
		t.Errorf("interval.StartHour() is not correct :%d", interval.StartHour())
	}
	if interval.StartMinute() != 0 {
		t.Errorf("interval.StartMinute() is not correct :%d", interval.StartMinute())
	}
	if interval.EndHour() != 10 {
		t.Errorf("interval.EndHour() is not correct :%d", interval.EndHour())
	}
	if interval.EndMinute() != 30 {
		t.Errorf("interval.EndMinute() is not correct :%d", interval.EndMinute())
	}
	expectedDuration, err := time.ParseDuration("30m")
	if err != nil {
		t.Fatalf("Failed to parse expected duration: %s", err)
	}
	if interval.Duration() != expectedDuration {
		t.Errorf("interval.Duration() is not correct :%s", interval.Duration())
	}
	if !interval.IsSameHour() {
		t.Errorf("interval.IsSameHour() is not correct :%t", interval.IsSameHour())
	}
	today := time.Now().Format("2006-01-02")
	timezone := time.Now().Local().Format("-0700 MST")
	expectedStringValue := fmt.Sprintf("[%s 10:00:00 %s-%s 10:30:00 %s]", today, timezone, today, timezone)
	if interval.String() != expectedStringValue {
		t.Errorf("interval.String() is not correct :%s != %s", expectedStringValue, interval.String())
	}
	if interval.ShortString() != "1000-1030" {
		t.Errorf("interval.ShortString() is not correct :%s", interval.ShortString())
	}
}

func TestStartDate(t *testing.T) {
	interval := NewInterval(10, 00, 10, 30)
	startYear, startMonth, startDay := interval.StartDate()
	nowYear, nowMonth, nowDay := time.Now().Date()
	if nowYear != startYear {
		t.Errorf("interval.StartDate() year is not correct: %d != %d", nowYear, startYear)
	}
	if nowMonth != startMonth {
		t.Errorf("interval.StartDate() year is not correct: %d != %d", nowMonth, startMonth)
	}
	if nowDay != startDay {
		t.Errorf("interval.StartDate() year is not correct: %d != %d", nowDay, startDay)
	}
}

func TestEndDate(t *testing.T) {
	interval := NewInterval(10, 00, 10, 30)
	endYear, endMonth, endDay := interval.EndDate()
	nowYear, nowMonth, nowDay := time.Now().Date()
	if nowYear != endYear {
		t.Errorf("interval.StartDate() year is not correct: %d != %d", nowYear, endYear)
	}
	if nowMonth != endMonth {
		t.Errorf("interval.StartDate() year is not correct: %s != %s", nowMonth, endMonth)
	}
	if nowDay != endDay {
		t.Errorf("interval.StartDate() year is not correct: %d != %d", nowDay, endDay)
	}
}
