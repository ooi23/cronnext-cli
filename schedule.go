package cronnext

import "time"

// Next returns up to count run times strictly after from.
func (s *Schedule) Next(from time.Time, count int) []time.Time {
	if count <= 0 {
		return nil
	}
	t := from.Truncate(time.Minute).Add(time.Minute)
	out := make([]time.Time, 0, count)
	limit := t.AddDate(5, 0, 0)
	for len(out) < count && t.Before(limit) {
		if s.matches(t) {
			out = append(out, t)
		}
		t = t.Add(time.Minute)
	}
	return out
}

func (s *Schedule) matches(t time.Time) bool {
	if !s.minute.values[t.Minute()] || !s.hour.values[t.Hour()] || !s.month.values[int(t.Month())] {
		return false
	}
	domMatch := s.dom.values[t.Day()]
	dowMatch := s.dow.values[int(t.Weekday())]
	switch {
	case s.dom.star && s.dow.star:
		return true
	case s.dom.star:
		return dowMatch
	case s.dow.star:
		return domMatch
	default:
		return domMatch || dowMatch
	}
}
