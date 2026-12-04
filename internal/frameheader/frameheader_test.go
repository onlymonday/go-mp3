// Copyright 2026 Hajime Hoshi
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package frameheader

import (
	"testing"
)

func TestFrameSize(t *testing.T) {
	testCases := []struct {
		desc      string
		version   uint32 // MPEG version bits: 3=MPEG-1, 2=MPEG-2, 0=MPEG-2.5
		layer     int    // layer bits: 1=Layer III
		bitrate   int    // bitrate index
		freq      int    // sampling frequency index
		padding   int
		expected  int
	}{
		{
			desc:     "MPEG-1 Layer III 128kbps 44100Hz no padding",
			version:  3, layer: 1, bitrate: 9, freq: 0, padding: 0,
			expected: 417,
		},
		{
			desc:     "MPEG-1 Layer III 128kbps 44100Hz padded",
			version:  3, layer: 1, bitrate: 9, freq: 0, padding: 1,
			expected: 418,
		},
		{
			desc:     "MPEG-2 Layer III 32kbps 22050Hz padded",
			version:  2, layer: 1, bitrate: 4, freq: 0, padding: 1,
			expected: 105,
		},
		{
			desc:     "MPEG-2 Layer III 32kbps 22050Hz no padding",
			version:  2, layer: 1, bitrate: 4, freq: 0, padding: 0,
			expected: 104,
		},
		{
			desc:     "MPEG-2 Layer III 16kbps 22050Hz padded",
			version:  2, layer: 1, bitrate: 2, freq: 0, padding: 1,
			expected: 53,
		},
		{
			desc:     "MPEG-2 Layer III 56kbps 24000Hz padded",
			version:  2, layer: 1, bitrate: 7, freq: 1, padding: 1,
			expected: 169,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			b1 := uint32(0xE0 | tc.version<<3 | uint32(tc.layer)<<1)
			b2 := uint32(tc.bitrate<<4 | tc.freq<<2 | tc.padding<<1)
			b3 := uint32(3 << 6) // single channel
			h := FrameHeader(0xFF<<24 | b1<<16 | b2<<8 | b3)

			got, err := h.FrameSize()
			if err != nil {
				t.Fatalf("FrameSize() error: %v", err)
			}
			if got != tc.expected {
				t.Errorf("FrameSize() = %d, want %d", got, tc.expected)
			}
		})
	}
}
