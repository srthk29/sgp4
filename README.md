# sgp4

> **AI Disclaimer:** This Go port, its test suite, and documentation were created with AI assistance using **Anti Gravity CLI** and **gemini-4-hydrogen HIGH**. While verified against the upstream `dnwrnr/sgp4` reference outputs and Spacetrack Report No. 3, review and validate independently before using in safety-critical or mission-critical systems.

Pure Go implementation of the SGP4/SDP4 satellite orbit propagation library, ported from [dnwrnr/sgp4](https://github.com/dnwrnr/sgp4) with zero external dependencies.

## Requirements

- Go 1.27+

## Installation

```bash
go get github.com/srthk29/sgp4
```

## Usage

```go
package main

import (
	"fmt"
	"log"

	"github.com/srthk29/sgp4"
)

func main() {
	tle, err := sgp4.NewNamedTle(
		"SAT NAME",
		"1 35683U 09041C   12289.23158813  .00000484  00000-0  89219-4 0  5863",
		"2 35683  98.0221 185.3682 0001499 100.5295 259.6088 14.69819587172294",
	)
	if err != nil {
		log.Fatal(err)
	}

	model, err := sgp4.NewSGP4(tle)
	if err != nil {
		log.Fatal(err)
	}

	eci, err := model.FindPositionAt(tle.Epoch())
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("ECI Position (km):", eci.Position())
	fmt.Println("Geodetic:", eci.ToGeodetic())
}
```

### Loading from CelesTrak CSV

```go
tles, err := sgp4.LoadCsvTleFile("testdata/geodetic.csv")
if err != nil {
	log.Fatal(err)
}
model, err := sgp4.NewSGP4(tles[0])
```

## Testing

```bash
go test -race ./...
```

See [docs/README.md](docs/README.md) for verification results against Spacetrack Report No. 3 (`spacetrk.pdf`) and `dnwrnr/sgp4`.

## License

Apache License 2.0 (matching upstream `dnwrnr/sgp4`).
