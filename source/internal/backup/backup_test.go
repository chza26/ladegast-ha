package backup

import (
	"io"
	"strings"
	"testing"
	"time"
)

type fakeSrc struct{}

func (fakeSrc) WriteBackup(w io.Writer) (int64, error) {
	n, err := io.WriteString(w, "data")
	return int64(n), err
}

func TestValidName(t *testing.T) {
	for name, want := range map[string]bool{
		"ladegast-20261213-030000-auto.db":              true,
		"ladegast-20261213-030000-update-2026.12.10.db": true,
		"../ladegast.db":                                false,
		"ladegast-20261213-030000-auto.db/../x":         false,
		"ladegast-20261213-030000-Auto.db":              false,
		"ladegast.db":                                   false,
	} {
		if ValidName(name) != want {
			t.Errorf("ValidName(%q) = %v", name, !want)
		}
	}
}

func TestCreateListPrune(t *testing.T) {
	m := New(t.TempDir(), fakeSrc{})
	clock := time.Date(2025, 1, 1, 3, 0, 0, 0, time.Local)
	m.now = func() time.Time { return clock }
	// 400 nights of automatic backups.
	for i := 0; i < 400; i++ {
		if _, err := m.Create(ReasonAuto); err != nil {
			t.Fatal(err)
		}
		clock = clock.Add(24 * time.Hour)
	}
	for i := 0; i < 25; i++ {
		if _, err := m.Create("Manuell"); err != nil {
			t.Fatal(err)
		}
		clock = clock.Add(time.Minute)
	}
	list, err := m.List()
	if err != nil {
		t.Fatal(err)
	}
	auto, other := 0, 0
	months := map[string]bool{}
	for _, b := range list {
		if b.Reason == ReasonAuto {
			auto++
			months[b.Time.Format("2006-01")] = true
		} else {
			other++
		}
		if b.Size != 4 {
			t.Errorf("%s size %d", b.Name, b.Size)
		}
	}
	if other != keepOther {
		t.Errorf("other = %d, want %d", other, keepOther)
	}
	// The last backup is on 2026-02-04: 7 days (29 Jan – 4 Feb, two months)
	// plus the newest of the 10 months before.
	if auto != keepDaily+keepMonthly-2 || len(months) != keepMonthly {
		t.Errorf("auto = %d in %d months", auto, len(months))
	}
	if !list[0].Time.After(list[len(list)-1].Time) || list[0].Reason != "manuell" {
		t.Errorf("not newest first: %v", list[0])
	}
}

func TestRunDue(t *testing.T) {
	m := New(t.TempDir(), fakeSrc{})
	clock := time.Date(2026, 12, 13, 1, 0, 0, 0, time.Local)
	m.now = func() time.Time { return clock }
	count := func() int { l, _ := m.List(); return len(l) }
	check := func() {
		// Run's check without the ticker.
		now := m.now()
		last := m.lastAuto()
		if last.IsZero() || now.Sub(last) > 25*time.Hour ||
			(now.Hour() >= 3 && last.Format("2006-01-02") != now.Format("2006-01-02")) {
			_, _ = m.Create(ReasonAuto)
		}
	}
	check()
	if count() != 1 {
		t.Fatal("no first backup")
	}
	clock = clock.Add(time.Hour) // 02:00
	check()
	if count() != 1 {
		t.Fatal("backup before 03:00")
	}
	clock = clock.Add(23 * time.Hour) // next day 01:00 — not yet
	check()
	clock = clock.Add(2 * time.Hour) // 03:00
	check()
	if count() != 2 {
		t.Fatalf("count = %d, want 2", count())
	}
	if !strings.HasSuffix(func() string { l, _ := m.List(); return l[0].Name }(), "-auto.db") {
		t.Error("wrong reason")
	}
}
