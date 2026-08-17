package fencecompact
import "context"
func Compact(ctx context.Context, steps int) error {
	for i := 0; i < steps; i++ {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	}
	return nil
}
