package fencecompact_test
import ("context"; "testing"; "github.com/LYH2263/go-fence-log/internal/fencecompact")
func TestCompactRespectsCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := fencecompact.Compact(ctx, 10); err == nil { t.Fatal("want cancel") }
}
