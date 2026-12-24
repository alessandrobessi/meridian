package processor

import (
	"github.com/alessandrobessi/meridian/internal/protocol"
)

func ProcessFrames(data []byte) (Result, error) {
	if len(data)%protocol.FrameSize != 0 {
		return Result{}, protocol.ErrInvalidFrameSize
	}

	var res Result

	for i := 0; i < len(data); i += protocol.FrameSize {
		dec, err := protocol.Decode(data[i : i+protocol.FrameSize])
		if err != nil {
			return Result{}, err
		}
		res.accumulate(dec)
	}

	return res, nil
}
