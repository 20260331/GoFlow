package execution

func CanTransition(from, to Status) bool {
	if from == to {
		return true
	}
	switch from {
	case Created:
		return to == Running || to == Canceled
	case Running:
		return to == Succeeded || to == Failed || to == Canceled || to == Paused
	case Paused:
		return to == Running || to == Canceled
	case Failed:
		return to == Running || to == Canceled
	default:
		return false
	}
}
