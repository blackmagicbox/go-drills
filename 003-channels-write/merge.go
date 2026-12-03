package logs

// Merge returns a channel that emits every line from stdout and stderr,
// and is closed once both inputs are closed. See README.md for the full spec.
func Merge(stdout, stderr <-chan string) <-chan string {
	out := make(chan string)

	go func() {
		// Runs when the loop ends, i.e. only after BOTH inputs are closed and drained.
		defer close(out)

		// A nil channel blocks forever, so select never picks its case.
		// We set an input to nil once it's closed; the loop runs while either is still open.
		for stdout != nil || stderr != nil {
			select {
			case line, ok := <-stdout:
				if !ok {
					stdout = nil // closed: disable this case
					continue
				}
				out <- line
			case line, ok := <-stderr:
				if !ok {
					stderr = nil // closed: disable this case
					continue
				}
				out <- line
			}
		}
	}()

	return out
}
