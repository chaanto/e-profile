package inbox

import (
	"errors"
	"maps"
	"slices"
	"testing"
	"testing/quick"
	"time"
)

func TestStateOf(t *testing.T) {
	// Given
	tests := []struct {
		name       string
		monthCount int
		want       State
	}{
		{name: "5 messages this month leaves the inbox open", monthCount: 5, want: "open"},
		{name: "6 messages this month makes the inbox filling", monthCount: 6, want: "filling"},
		{name: "9 messages this month keeps the inbox filling", monthCount: 9, want: "filling"},
		{name: "10 messages this month makes the inbox full", monthCount: 10, want: "full"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// When
			got := StateOf(test.monthCount)

			// Then
			if got != test.want {
				t.Errorf("StateOf(%d) = %q, want %q", test.monthCount, got, test.want)
			}
		})
	}
}

func TestStateOfPropertyLargerCountNeverGivesEarlierState(t *testing.T) {
	// Given any two monthly counts from zero to just under twice the capacity
	stateOrder := []State{"open", "filling", "full"}
	countSpan := 2 * Capacity
	isMonotonic := func(first, second uint8) bool {
		firstCount, secondCount := int(first)%countSpan, int(second)%countSpan
		lowerCount, higherCount := min(firstCount, secondCount), max(firstCount, secondCount)

		// When
		lowerState, higherState := StateOf(lowerCount), StateOf(higherCount)

		// Then
		lowerRank, higherRank := slices.Index(stateOrder, lowerState), slices.Index(stateOrder, higherState)
		return lowerRank >= 0 && lowerRank <= higherRank
	}
	if err := quick.Check(isMonotonic, nil); err != nil {
		t.Errorf("a larger monthly count gave an earlier state: %v", err)
	}
}

func TestWindow(t *testing.T) {
	// Given
	tokyo := loadTokyo(t)
	tests := []struct {
		name string
		now  time.Time
		want Bounds
	}{
		{
			name: "last minute of December counts in December and reopens on New Year",
			now:  time.Date(2026, time.December, 31, 23, 59, 0, 0, tokyo),
			want: Bounds{
				MonthStart: time.Date(2026, time.December, 1, 0, 0, 0, 0, tokyo),
				HourAgo:    time.Date(2026, time.December, 31, 22, 59, 0, 0, tokyo),
				Reopens:    time.Date(2027, time.January, 1, 0, 0, 0, 0, tokyo),
			},
		},
		{
			name: "midnight on New Year starts the January month",
			now:  time.Date(2027, time.January, 1, 0, 0, 0, 0, tokyo),
			want: Bounds{
				MonthStart: time.Date(2027, time.January, 1, 0, 0, 0, 0, tokyo),
				HourAgo:    time.Date(2026, time.December, 31, 23, 0, 0, 0, tokyo),
				Reopens:    time.Date(2027, time.February, 1, 0, 0, 0, 0, tokyo),
			},
		},
		{
			name: "10:01 looks back to 09:01 for the hourly limit",
			now:  time.Date(2026, time.December, 17, 10, 1, 0, 0, tokyo),
			want: Bounds{
				MonthStart: time.Date(2026, time.December, 1, 0, 0, 0, 0, tokyo),
				HourAgo:    time.Date(2026, time.December, 17, 9, 1, 0, 0, tokyo),
				Reopens:    time.Date(2027, time.January, 1, 0, 0, 0, 0, tokyo),
			},
		},
		{
			name: "UTC instant already on the 1st in Tokyo counts in the new Tokyo month",
			now:  time.Date(2026, time.November, 30, 15, 0, 0, 0, time.UTC),
			want: Bounds{
				MonthStart: time.Date(2026, time.December, 1, 0, 0, 0, 0, tokyo),
				HourAgo:    time.Date(2026, time.November, 30, 14, 0, 0, 0, time.UTC),
				Reopens:    time.Date(2027, time.January, 1, 0, 0, 0, 0, tokyo),
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// When
			got := Window(test.now, tokyo)

			// Then
			assertSameInstant(t, "MonthStart", got.MonthStart, test.want.MonthStart)
			assertSameInstant(t, "HourAgo", got.HourAgo, test.want.HourAgo)
			assertSameInstant(t, "Reopens", got.Reopens, test.want.Reopens)
		})
	}
}

func TestAdmit(t *testing.T) {
	// Given
	tests := []struct {
		name   string
		counts Counts
		want   Decision
	}{
		{name: "quiet month and quiet hour is admitted", counts: Counts{Month: 3}, want: Admitted},
		{name: "10 messages this month is refused as inbox full", counts: Counts{Month: 10}, want: InboxFull},
		{name: "5 from the same email this hour is refused as too many", counts: Counts{Month: 3, SenderHour: 5}, want: TooMany},
		{name: "5 from the same network address this hour is refused as too many", counts: Counts{Month: 3, NetworkHour: 5}, want: TooMany},
		{name: "full inbox wins over a sender at the hourly limit", counts: Counts{Month: 10, SenderHour: 5}, want: InboxFull},
		{name: "4 from the same email this hour is admitted", counts: Counts{Month: 3, SenderHour: 4}, want: Admitted},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// When
			got := Admit(test.counts)

			// Then
			if got != test.want {
				t.Errorf("Admit(%+v) = %d, want %d", test.counts, got, test.want)
			}
		})
	}
}

func TestAdmitPropertyFullMonthAlwaysAnswersInboxFull(t *testing.T) {
	// Given any month at or past capacity and any hourly counts
	answersInboxFull := func(messagesPastCapacity uint16, senderHour, networkHour int) bool {
		counts := Counts{Month: Capacity + int(messagesPastCapacity), SenderHour: senderHour, NetworkHour: networkHour}

		// When
		decision := Admit(counts)

		// Then
		return decision == InboxFull
	}
	if err := quick.Check(answersInboxFull, nil); err != nil {
		t.Errorf("a full month did not answer inbox full: %v", err)
	}
}

func TestNewMessageAcceptsTrimmedInput(t *testing.T) {
	// Given
	name, email, text := "  Aiko Tanaka ", "\taiko@example.jp\n", "  Hello from Tokyo.  "

	// When
	message, err := NewMessage(name, email, text)

	// Then
	if err != nil {
		t.Fatalf("NewMessage returned error %v, want a message", err)
	}
	if message.Name() != "Aiko Tanaka" || message.Email() != "aiko@example.jp" || message.Text() != "Hello from Tokyo." {
		t.Errorf("NewMessage = (%q, %q, %q), want trimmed (%q, %q, %q)",
			message.Name(), message.Email(), message.Text(), "Aiko Tanaka", "aiko@example.jp", "Hello from Tokyo.")
	}
}

func TestNewMessageRejectsInvalidInput(t *testing.T) {
	// Given
	tests := []struct {
		name                   string
		guestName, email, text string
		want                   FieldErrors
	}{
		{name: "empty name is required", guestName: "", email: "aiko@example.jp", text: "Hello", want: FieldErrors{"name": "required"}},
		{name: "spaces-only name is required", guestName: "   ", email: "aiko@example.jp", text: "Hello", want: FieldErrors{"name": "required"}},
		{name: "email without a domain is invalid", guestName: "Aiko", email: "aiko@", text: "Hello", want: FieldErrors{"email": "invalid"}},
		{name: "empty text is required", guestName: "Aiko", email: "aiko@example.jp", text: "", want: FieldErrors{"message": "required"}},
		{name: "all fields empty reports all three", guestName: "", email: "", text: "", want: FieldErrors{"name": "required", "email": "required", "message": "required"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// When
			_, err := NewMessage(test.guestName, test.email, test.text)

			// Then
			var fieldErrors FieldErrors
			if !errors.As(err, &fieldErrors) {
				t.Fatalf("NewMessage error = %v, want FieldErrors", err)
			}
			if !maps.Equal(fieldErrors, test.want) {
				t.Errorf("NewMessage field errors = %v, want %v", fieldErrors, test.want)
			}
		})
	}
}

func TestFieldErrorsErrorListsFieldsInAlphabeticalOrder(t *testing.T) {
	// Given
	fieldErrors := FieldErrors{"name": "required", "message": "required", "email": "invalid"}

	// When
	got := fieldErrors.Error()

	// Then
	want := "message rejected: email invalid, message required, name required"
	if got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func loadTokyo(t *testing.T) *time.Location {
	t.Helper()
	tokyo, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		t.Fatalf("load Asia/Tokyo zone: %v", err)
	}
	return tokyo
}

func assertSameInstant(t *testing.T, field string, got, want time.Time) {
	t.Helper()
	if !got.Equal(want) {
		t.Errorf("%s = %v, want %v", field, got, want)
	}
}
