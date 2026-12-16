package sgp4

import (
	"bufio"
	"io"
	"os"
)

// LoadCsvTleFile reads a CelesTrak CSV file and returns the parsed TLEs.
// The first non-EOF line (the CSV header) and any empty lines are skipped.
func LoadCsvTleFile(filename string) ([]*Tle, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	return LoadCsvTleReader(f)
}

// LoadCsvTleReader parses CelesTrak CSV records from r, skipping the header row and empty lines.
func LoadCsvTleReader(r io.Reader) ([]*Tle, error) {
	scanner := bufio.NewScanner(r)
	var tles []*Tle
	headerSkipped := false

	for scanner.Scan() {
		line := scanner.Text()
		if !headerSkipped {
			headerSkipped = true
			continue
		}
		if line == "" || line == "\r" {
			continue
		}
		tle, err := TleFromCsv(line)
		if err != nil {
			return nil, err
		}
		tles = append(tles, tle)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return tles, nil
}
