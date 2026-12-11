package domain

import "time"

type Result struct {
	TaskID   uint64
	DroneID  uint64
	Status   string
	Duration time.Duration
	Error    string
}

type Summary struct {
	Rejected  uint64
	Accepted  uint64
	Completed uint64
	Failed    uint64
	Canceled  uint64
}

func (s *Summary) Add(res Result) {
	switch res.Status {
	case COMPLETED:
		s.Completed++
	case FAILED:
		s.Failed++
	case CANCELED:
		s.Canceled++
	}
}

func (s Summary) IsBalanced() bool {
	return s.Accepted == s.Completed+s.Failed+s.Canceled
}
