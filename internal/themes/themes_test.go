package themes

import "testing"

type group struct {
	title string
	notes []string
}

func g(title string, notes ...string) group { return group{title, notes} }

// Written by hand to look like retro notes; no real team wrote any of it, so
// the precision and recall it gives are a guard against regressions, not a
// measurement.
var corpus = []struct {
	a, b group
	same bool
}{
	{g("Flaky CI"), g("CI is flaky again"), true},
	{g("Flaky CI"), g("", "CI was flaky nearly every day and blocked the hotfix"), true},
	{g("Flaky CI", "The checkout test failed nine times"), g("Flaky checkout tests", "CI failed on the checkout test and passed on retry"), true},
	{g("Who owns alerts"), g("Alerts have no owner"), true},
	{g("Who owns the alerts channel"), g("Alerts channel ownership"), true},
	{g("Noisy alerts"), g("Alerting is too noisy"), true},
	{g("Pairing"), g("Pairing"), true},
	{g("Pairing"), g("More pairing"), true},
	{g("Code reviews are slow"), g("Slow code reviews"), true},
	{g("Slow PR reviews"), g("PR reviews take too long"), true},
	{g("Friday deploys"), g("Deploying on a Friday"), true},
	{g("On-call handover"), g("The on-call handovers"), true},
	{g("Standups run over"), g("Standup always runs over"), true},
	{g("Staging is down"), g("Staging keeps going down"), true},
	{g("Unclear requirements"), g("Requirements were unclear"), true},
	{g("Release notes"), g("Release notes"), true},
	{g("Too many meetings"), g("Meeting overload"), true},
	{g("Design handoff"), g("Handoff from design was messy"), true},
	{g("Tech debt in billing"), g("Billing tech debt"), true},
	{g("Onboarding docs"), g("The onboarding docs are out of date"), true},
	{g("Slow builds"), g("The build takes twenty minutes"), true},
	{g("Scope creep"), g("Scope crept in halfway through"), true},
	{g("", "Nobody knew the payments runbook existed", "Payments runbook is missing the rollback"), g("Payments runbook"), true},
	{g("Estimates were way off"), g("Our estimates are off again"), true},

	{g("Release notes"), g("Release on Friday"), false},
	{g("Release notes"), g("Meeting notes"), false},
	{g("Slow code reviews"), g("Slow code builds"), false},
	{g("Design review was late"), g("Code review was late"), false},
	{g("On-call handover"), g("On-call rota"), false},
	{g("Flaky CI"), g("CI is fast now"), false},
	{g("Flaky CI"), g("Flaky wifi in the office"), false},
	{g("Noisy alerts"), g("Noisy office"), false},
	{g("Good teamwork"), g("Good release"), false},
	{g("Good"), g("Good"), false},
	{g("Pairing on the billing migration"), g("Billing migration ran late"), false},
	{g("Billing migration"), g("Billing support tickets"), false},
	{g("Customer support"), g("Customer demo"), false},
	{g("Test data"), g("Test coverage"), false},
	{g("Staging environment"), g("Production environment"), false},
	{g("Search is slow"), g("Search relevance"), false},
	{g("New joiners"), g("New laptop"), false},
	{g("Slow builds"), g("Slow reviews"), false},
	{g("", "We shipped the new checkout and customers love it"), g("", "The checkout test failed on every new branch"), false},
	{g("Checkout redesign"), g("Checkout tests"), false},
	{g("Team lunch"), g("Team goals"), false},
	{g("", "Release was late because the notes were not ready"), g("Release notes"), false},
	{g("API docs"), g("API errors"), false},
	{g("Sprint planning"), g("Sprint review"), false},
	{g("Mobile release"), g("Web release"), false},
	{g("Too many bugs"), g("Too many tickets"), false},
}

func TestSameOnTheCorpus(t *testing.T) {
	var m Matcher
	var right, wrong, missed int
	for _, c := range corpus {
		a, b := New(c.a.title, c.a.notes...), New(c.b.title, c.b.notes...)
		got := m.Same(a, b)
		if back := m.Same(b, a); back != got {
			t.Errorf("%v and %v: %v one way, %v the other", c.a, c.b, got, back)
		}
		switch {
		case got && c.same:
			right++
		case got:
			wrong++
			t.Errorf("wrongly matched %v and %v", c.a, c.b)
		case c.same:
			missed++
			t.Logf("missed %v and %v", c.a, c.b)
		}
	}
	precision, recall := float64(right)/float64(right+wrong), float64(right)/float64(right+missed)
	t.Logf("precision %.2f, recall %.2f over %d pairs", precision, recall, len(corpus))
	if recall < 0.7 {
		t.Errorf("recall fell to %.2f", recall)
	}
}

func TestWordsThatFillARetroSayLess(t *testing.T) {
	m := NewMatcher([][]Text{
		{New("Falcon launch"), New("Falcon outage"), New("Falcon hiring"), New("Parking")},
		{New("Falcon budget"), New("Falcon demo"), New("Falcon wifi"), New("Lunch")},
	})
	if m.Same(New("Falcon"), New("Falcon")) {
		t.Error("matched on a word most groups use")
	}
	if !m.Same(New("Falcon outage"), New("Another Falcon outage")) {
		t.Error("missed the rare word beside it")
	}
}

func TestComingBackEveryTimeStillMatches(t *testing.T) {
	m := NewMatcher([][]Text{{New("Flaky CI")}, {New("Flaky CI"), New("Lunch")}, {New("CI was flaky")}})
	if !m.Same(New("Flaky CI"), New("CI is flaky, checkout especially")) {
		t.Error("a theme stopped matching because it recurs")
	}
}

func TestAbout(t *testing.T) {
	flaky := New("Flaky CI", "The checkout test failed nine times", "Quarantine tests that fail and pass on retry")
	var m Matcher
	for action, want := range map[string]bool{
		"Quarantine tests that pass on retry": true,
		"Find out why CI is so flaky":         true,
		"Write the payments rollback runbook": false,
		"Test the new laptops":                false,
		"Fix the tests":                       false,
	} {
		if got := m.About(action, flaky); got != want {
			t.Errorf("%q: %v", action, got)
		}
	}
}

func TestNothingToGoOn(t *testing.T) {
	var m Matcher
	for _, empty := range []Text{New(""), New("", ""), New("", "👍"), New("It was the day", "We did it")} {
		if m.Same(empty, empty) || m.Same(empty, New("Flaky CI")) || m.About("", empty) {
			t.Errorf("%+v matched", empty)
		}
	}
}
