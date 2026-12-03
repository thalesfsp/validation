package validation_test

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/thalesfsp/validation"
)

type TestStruct struct {
	Name  string    `validate:"stringContains=example"`
	Date1 time.Time `validate:"dateBefore=now"`
	Date2 time.Time `validate:"dateAfter=now"`
	Date3 time.Time `validate:"dateBefore=2030-01-01"`
	Date4 time.Time `validate:"dateAfter=2000-01-01"`
}

func TestValidation(t *testing.T) {
	const validName = "This is an example string"

	testCases := []struct {
		name          string
		testStruct    TestStruct
		expectedError bool
	}{
		{
			name: "Valid struct",
			testStruct: TestStruct{
				Name:  validName,
				Date1: time.Now().Add(-time.Minute),
				Date2: time.Now().Add(time.Minute),
				Date3: time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC),
				Date4: time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			expectedError: false,
		},
		{
			name: "Invalid name",
			testStruct: TestStruct{
				Name:  "This is not a valid string",
				Date1: time.Now().Add(-time.Minute),
				Date2: time.Now().Add(time.Minute),
				Date3: time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC),
				Date4: time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			expectedError: true,
		},
		{
			name: "Invalid Date1",
			testStruct: TestStruct{
				Name:  validName,
				Date1: time.Now().Add(time.Minute),
				Date2: time.Now().Add(time.Minute),
				Date3: time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC),
				Date4: time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			expectedError: true,
		},
		{
			name: "Invalid Date2",
			testStruct: TestStruct{
				Name:  validName,
				Date1: time.Now().Add(-time.Minute),
				Date2: time.Now().Add(-time.Minute),
				Date3: time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC),
				Date4: time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			expectedError: true,
		},
		{
			name: "Invalid Date3",
			testStruct: TestStruct{
				Name:  validName,
				Date1: time.Now().Add(-time.Minute),
				Date2: time.Now().Add(time.Minute),
				Date3: time.Date(2040, 1, 1, 0, 0, 0, 0, time.UTC),
				Date4: time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			expectedError: true,
		},
		{
			name: "Invalid Date4",
			testStruct: TestStruct{
				Name:  validName,
				Date1: time.Now().Add(-time.Minute),
				Date2: time.Now().Add(time.Minute),
				Date3: time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC),
				Date4: time.Date(1999, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			expectedError: true,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := validation.Validate(&tc.testStruct)
			if tc.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

type Test struct {
	A string `validate:"gte=1"`
}

func TestValidationConcurrent(t *testing.T) {
	input := Test{A: "1"}

	var calls sync.WaitGroup

	for range 100 {
		calls.Go(func() {
			for range 1000 {
				assert.NoError(t, validation.Validate(&input))
			}
		})
	}

	calls.Wait()
}

func TestDateTagRejectsInvalidConstraints(t *testing.T) {
	for _, tc := range []struct {
		name  string
		tag   string
		input any
	}{
		{"malformed after date", "dateAfter", struct {
			Date time.Time `validate:"dateAfter=not-a-date"`
		}{Date: time.Time{}}},
		{"malformed before date", "dateBefore", struct {
			Date time.Time `validate:"dateBefore=not-a-date"`
		}{Date: time.Time{}}},
		{"non-date after field", "dateAfter", struct {
			Date int `validate:"dateAfter=2030-01-01"`
		}{Date: 1}},
		{"non-date before field", "dateBefore", struct {
			Date int `validate:"dateBefore=2030-01-01"`
		}{Date: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.ErrorContains(t, validation.Validate(tc.input), "failed on the '"+tc.tag+"' tag")
		})
	}
}

func TestDateTagAcceptsExactBoundary(t *testing.T) {
	type dateLimits struct {
		Before time.Time `validate:"dateBefore=2030-01-01"`
		After  time.Time `validate:"dateAfter=2030-01-01"`
	}

	boundary := time.Date(2030, time.January, 1, 0, 0, 0, 0, time.UTC)
	assert.NoError(t, validation.Validate(dateLimits{Before: boundary, After: boundary}))
}

// Benchmark validation.
func BenchmarkValidation(b *testing.B) {
	input := Test{A: "1"}
	for b.Loop() {
		err := validation.Validate(&input)
		if err != nil {
			b.Fatal(err)
		}
	}
}
