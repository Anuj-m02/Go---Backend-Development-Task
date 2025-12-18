package service

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	now := time.Now()
	
	tests := []struct {
		name     string
		dob       time.Time
		expectedAge int
	}{
		{
			name:     "Person born today",
			dob:       now,
			expectedAge: 0,
		},
		{
			name:     "Person born exactly one year ago",
			dob:       now.AddDate(-1, 0, 0),
			expectedAge: 1,
		},
		{
			name:     "Person born 25 years ago, birthday passed",
			dob:       now.AddDate(-25, -6, 0),
			expectedAge: 25,
		},
		{
			name:     "Person born 25 years ago, birthday not yet passed",
			dob:       now.AddDate(-25, 6, 0),
			expectedAge: 24,
		},
		{
			name:     "Person born 30 years ago, birthday today",
			dob:       time.Date(now.Year()-30, now.Month(), now.Day(), 0, 0, 0, 0, time.UTC),
			expectedAge: 30,
		},
		{
			name:     "Person born 50 years ago",
			dob:       now.AddDate(-50, 0, 0),
			expectedAge: 50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			age := CalculateAge(tt.dob)
			if age != tt.expectedAge {
				t.Errorf("CalculateAge() = %v, want %v", age, tt.expectedAge)
			}
		})
	}
}

func TestCalculateAgeEdgeCases(t *testing.T) {
	now := time.Now()
	
	// Test birthday today
	birthdayToday := time.Date(now.Year()-30, now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	age := CalculateAge(birthdayToday)
	if age != 30 {
		t.Errorf("CalculateAge() for birthday today = %v, want 30", age)
	}

	// Test birthday tomorrow
	birthdayTomorrow := time.Date(now.Year()-30, now.Month(), now.Day()+1, 0, 0, 0, 0, time.UTC)
	age = CalculateAge(birthdayTomorrow)
	if age != 29 {
		t.Errorf("CalculateAge() for birthday tomorrow = %v, want 29", age)
	}

	// Test birthday yesterday
	birthdayYesterday := time.Date(now.Year()-30, now.Month(), now.Day()-1, 0, 0, 0, 0, time.UTC)
	age = CalculateAge(birthdayYesterday)
	if age != 30 {
		t.Errorf("CalculateAge() for birthday yesterday = %v, want 30", age)
	}
}

