package cineforge

import (
	"fmt"
	"os"
)

// Use the system package locations on Linux rather than searching an
// environment-controlled PATH for executables. Install FFmpeg using the
// distribution's package manager; these directories must be administrator-owned.
const (
	FFmpegPath  = "/usr/bin/ffmpeg"
	FFprobePath = "/usr/bin/ffprobe"
)

// CheckMediaTools verifies the same paths used during planning and rendering.
func CheckMediaTools() error {
	for _, path := range []string{FFmpegPath, FFprobePath} {
		info, err := os.Stat(path)
		if err != nil {
			return fmt.Errorf("media tool %s: %w", path, err)
		}
		if !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
			return fmt.Errorf("media tool %s is not an executable regular file", path)
		}
		if info.Mode().Perm()&0022 != 0 {
			return fmt.Errorf("media tool %s must not be group- or world-writable", path)
		}
	}
	return nil
}
