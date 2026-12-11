package job

import (
	"bufio"
	"io"
	"os"
	"slices"
)

func (writer *logWriter) capture(output io.Reader) error {
	// Keep early errors even if parallel build output rotates them out of the log.
	reader := bufio.NewReaderSize(io.TeeReader(output, writer), 32*1024)
	var firstErrors []string
	var tail []string
	var err error
	for err == nil {
		var data []byte
		data, err = reader.ReadSlice('\n')
		line := boundedLine(data)
		// The full line goes to disk. Only its prefix belongs in the receipt.
		for err == bufio.ErrBufferFull {
			_, err = reader.ReadSlice('\n')
		}

		if line == "" {
			continue
		}

		if len(firstErrors) < 4 && isDiagnostic(line) && !slices.Contains(firstErrors, line) {
			firstErrors = append(firstErrors, line)
		}

		if len(tail) == 8 {
			tail = slices.Delete(tail, 0, 1)
		}
		tail = append(tail, line)
	}

	writer.diagnostics = firstErrors
	if len(firstErrors) > 0 && len(tail) > 4 {
		tail = tail[len(tail)-4:]
	}

	for _, line := range tail {
		if !slices.Contains(writer.diagnostics, line) {
			writer.diagnostics = append(writer.diagnostics, line)
		}
	}
	if err == io.EOF {
		return nil
	}

	return err
}

func (writer *logWriter) Write(data []byte) (int, error) {
	writer.mu.Lock()
	defer writer.mu.Unlock()
	if writer.size+int64(len(data)) > logLimit {
		if err := writer.file.Close(); err != nil {
			return 0, err
		}

		if err := os.Remove(writer.path + ".1"); err != nil && !os.IsNotExist(err) {
			return 0, err
		}

		if err := os.Rename(writer.path, writer.path+".1"); err != nil {
			return 0, err
		}

		file, err := os.OpenFile(writer.path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
		if err != nil {
			return 0, err
		}

		writer.file = file
		writer.size = 0
		writer.rotated = true
	}

	count, err := writer.file.Write(data)
	writer.size += int64(count)
	writer.total += int64(count)
	return count, err
}

func (writer *logWriter) progress() (int64, bool) {
	writer.mu.Lock()
	defer writer.mu.Unlock()
	return writer.total, writer.rotated
}
