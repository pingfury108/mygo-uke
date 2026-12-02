//go:build !ios

package pipeline

// archiveSource keeps the absolute path on desktop, where projects have
// always pointed at the video where the user chose it.
func archiveSource(_, source string) (string, error) {
	return source, nil
}
