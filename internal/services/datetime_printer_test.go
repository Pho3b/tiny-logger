package services

import (
	"testing"
	"time"

	"github.com/Pho3b/tiny-logger/shared"
	"github.com/stretchr/testify/assert"
)

func TestDateTimePrinter_PrintDateTime(t *testing.T) {
	// Create a DateTimePrinter instance with a mocked timeNow function.
	// The fixed time is in the future on purpose: the background refresher sleeps until the second
	// after it, with a past time the sleep would be negative and the goroutine would spin at full CPU.
	dateTimePrinter := &DateTimePrinter{
		timeNow: func() time.Time { // mock time.Now to return a fixed time
			return time.Date(4000, time.November, 1, 15, 30, 45, 0, time.UTC)
		},
	}

	t.Run("Return both date and time", func(t *testing.T) {
		dateRes, timeRes, unixTs := dateTimePrinter.RetrieveDateTime(shared.IT, true, true)
		assert.Empty(t, unixTs)
		assert.NotEmpty(t, dateRes)
		assert.NotEmpty(t, timeRes)
		assert.Equal(t, "01/11/4000 15:30:45", dateRes+" "+timeRes)
	})

	t.Run("Return date only", func(t *testing.T) {
		dateRes, timeRes, unixTs := dateTimePrinter.RetrieveDateTime(shared.IT, true, false)
		assert.Equal(t, "01/11/4000", dateRes)
		assert.Equal(t, "", timeRes)
		assert.Equal(t, "", unixTs)
	})

	t.Run("Return time only", func(t *testing.T) {
		dateRes, timeRes, unixTs := dateTimePrinter.RetrieveDateTime(shared.IT, false, true)
		assert.Equal(t, "", dateRes)
		assert.Equal(t, "15:30:45", timeRes)
		assert.Equal(t, "", unixTs)
	})

	t.Run("Return empty string when both flags are false", func(t *testing.T) {
		dateRes, timeRes, dateTimeRes := dateTimePrinter.RetrieveDateTime(shared.IT, false, false)
		assert.Equal(t, "", dateRes)
		assert.Equal(t, "", timeRes)
		assert.Equal(t, "", dateTimeRes)
	})
}

func TestDateTimePrinter_Formats(t *testing.T) {
	// Using a future time to prevent the background goroutines from spinning
	// (since time.Sleep has depended on a real clock vs. mocked time).
	// 2099-11-01 15:30:45 UTC
	fixedFutureTime := time.Date(2099, time.November, 1, 15, 30, 45, 0, time.UTC)

	dateTimePrinter := &DateTimePrinter{
		timeNow: func() time.Time {
			return fixedFutureTime
		},
	}

	tests := []struct {
		name         string
		format       shared.DateTimeFormat
		wantDate     string
		wantTime     string
		wantCombined string
	}{
		{
			name:         "IT Format",
			format:       shared.IT,
			wantDate:     "01/11/2099",
			wantTime:     "15:30:45",
			wantCombined: "01/11/2099 15:30:45",
		},
		{
			name:         "US Format",
			format:       shared.US,
			wantDate:     "11/01/2099",
			wantTime:     "03:30:45 PM",
			wantCombined: "11/01/2099 03:30:45 PM",
		},
		{
			name:         "JP Format",
			format:       shared.JP,
			wantDate:     "2099/11/01",
			wantTime:     "03:30:45 PM",
			wantCombined: "2099/11/01 03:30:45 PM",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dateRes, timeRes, unixTs := dateTimePrinter.RetrieveDateTime(tt.format, true, true)
			assert.NotEmpty(t, dateRes)
			assert.NotEmpty(t, timeRes)
			assert.Empty(t, unixTs)
			assert.Equal(t, tt.wantCombined, dateRes+" "+timeRes)

			// Also test individual components
			d, tRes, _ := dateTimePrinter.RetrieveDateTime(tt.format, true, false)
			assert.Equal(t, tt.wantDate, d)
			assert.Empty(t, tRes)

			d, tRes, _ = dateTimePrinter.RetrieveDateTime(tt.format, false, true)
			assert.Empty(t, d)
			assert.Equal(t, tt.wantTime, tRes)
		})
	}
}

func TestDateTimePrinter_UnixTimestamp(t *testing.T) {
	// Use future time to avoid spin loop
	fixedFutureTime := time.Date(2099, time.November, 1, 15, 30, 45, 0, time.UTC)
	expectedUnix := "4097230245" // 2099-11-01 15:30:45 UTC

	dateTimePrinter := &DateTimePrinter{
		timeNow: func() time.Time {
			return fixedFutureTime
		},
	}

	t.Run("Return unix timestamp combined", func(t *testing.T) {
		dateRes, timeRes, dateTimeRes := dateTimePrinter.RetrieveDateTime(shared.UnixTimestamp, true, true)
		assert.Empty(t, dateRes)
		assert.Empty(t, timeRes)
		assert.Equal(t, expectedUnix, dateTimeRes)
	})

	t.Run("Return unix timestamp with date flag only", func(t *testing.T) {
		dateRes, timeRes, dateTimeRes := dateTimePrinter.RetrieveDateTime(shared.UnixTimestamp, true, false)
		assert.Empty(t, dateRes)
		assert.Empty(t, timeRes)
		assert.Equal(t, expectedUnix, dateTimeRes)
	})

	t.Run("Return unix timestamp with time flag only", func(t *testing.T) {
		dateRes, timeRes, dateTimeRes := dateTimePrinter.RetrieveDateTime(shared.UnixTimestamp, false, true)
		assert.Empty(t, dateRes)
		assert.Empty(t, timeRes)
		assert.Equal(t, expectedUnix, dateTimeRes)
	})
}

func TestNewDateTimePrinter(t *testing.T) {
	assert.NotNil(t, GetDateTimePrinter())
	assert.IsType(t, &DateTimePrinter{}, GetDateTimePrinter())
}

func TestDateTimePrinter_FullSecondUpdate(t *testing.T) {
	dateTimePrinter := GetDateTimePrinter()

	t.Run("Return both date and time", func(t *testing.T) {
		dateRes, timeRes, _ := dateTimePrinter.RetrieveDateTime(shared.IT, true, true)
		assert.NotEmpty(t, dateRes)
		assert.NotEmpty(t, timeRes)

		prevTime := dateTimePrinter.cachedTimes[shared.IT]
		time.Sleep(2 * time.Second)
		currTime := dateTimePrinter.cachedTimes[shared.IT]

		assert.NotEqual(t, prevTime, currTime,
			"The current %s time should have changed from previous time", currTime, prevTime)
	})
}

func TestDateTimePrinter_StartsLazilyOnFirstRetrieve(t *testing.T) {
	fixedFutureTime := time.Date(2099, time.November, 1, 15, 30, 45, 0, time.UTC)
	dateTimePrinter := &DateTimePrinter{timeNow: func() time.Time { return fixedFutureTime }}

	assert.Nil(t, dateTimePrinter.cachedTimes[shared.IT].Load(), "nothing is cached before the first use")
	assert.Nil(t, dateTimePrinter.currentUnix.Load())

	_, timeRes, _ := dateTimePrinter.RetrieveDateTime(shared.IT, false, true)
	assert.Equal(t, "15:30:45", timeRes)
	assert.NotNil(t, dateTimePrinter.currentUnix.Load())

	// Further calls must not re-initialize (no second goroutine).
	_, timeRes, _ = dateTimePrinter.RetrieveDateTime(shared.IT, false, true)
	assert.Equal(t, "15:30:45", timeRes)
}
