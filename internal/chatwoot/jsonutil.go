package chatwoot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

type UnixTimestamp int64

func (t *UnixTimestamp) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if bytes.Equal(b, []byte("null")) {
		*t = 0
		return nil
	}

	if len(b) > 0 && b[0] == '"' && b[len(b)-1] == '"' {
		s, err := strconv.Unquote(string(b))
		if err != nil {
			return err
		}
		// try integer string
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			if n >= 1_000_000_000_000 {
				*t = UnixTimestamp(n / 1000)
			} else {
				*t = UnixTimestamp(n)
			}
			return nil
		}
		// try RFC3339
		if tm, err := time.Parse(time.RFC3339, s); err == nil {
			*t = UnixTimestamp(tm.Unix())
			return nil
		}
		return fmt.Errorf("invalid created_at string")
	}

	// try number
	var num json.Number
	if err := json.Unmarshal(b, &num); err != nil {
		return err
	}
	n, err := num.Int64()
	if err != nil {
		return err
	}
	if n >= 1_000_000_000_000 {
		*t = UnixTimestamp(n / 1000)
	} else {
		*t = UnixTimestamp(n)
	}
	return nil
}


