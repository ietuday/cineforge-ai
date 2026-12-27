package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"

	"github.com/ietuday/cineforge-ai/internal/cineforge"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: cineforge doctor | plan | render; use command -h for options")
	}
	switch args[0] {
	case "doctor":
		return doctor()
	case "plan":
		return runPlan(ctx, args[1:])
	case "render":
		return runRender(ctx, args[1:])
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func doctor() error {
	if err := cineforge.CheckMediaTools(); err != nil {
		return err
	}
	fmt.Println("ffmpeg", cineforge.FFmpegPath)
	fmt.Println("ffprobe", cineforge.FFprobePath)
	return nil
}

func runPlan(ctx context.Context, args []string) error {
	f := flag.NewFlagSet("plan", flag.ContinueOnError)
	audio := f.String("audio", "", "narration file")
	images := f.String("images", "", "image directory")
	out := f.String("out", "timeline.json", "new timeline JSON")
	cfg := f.String("config", "", "optional JSON configuration")
	tr := f.String("transcript", "", "optional transcript JSON")
	if err := f.Parse(args); err != nil {
		return err
	}
	if *audio == "" || *images == "" || f.NArg() != 0 {
		return fmt.Errorf("plan requires --audio and --images")
	}
	c := cineforge.DefaultConfig()
	if *cfg != "" {
		if err := cineforge.LoadJSON(*cfg, &c); err != nil {
			return err
		}
	}
	cues, err := loadCues(*tr)
	if err != nil {
		return err
	}
	return plan(ctx, *audio, *images, *out, c, cues)
}

func loadCues(path string) ([]cineforge.Cue, error) {
	if path == "" {
		return nil, nil
	}
	var t cineforge.Transcript
	if err := cineforge.LoadJSON(path, &t); err != nil {
		return nil, err
	}
	return t.Segments, nil
}

func plan(ctx context.Context, audio, images, out string, c cineforge.Config, cues []cineforge.Cue) error {
	d, err := cineforge.AudioDuration(ctx, audio)
	if err != nil {
		return err
	}
	paths, err := cineforge.Images(images)
	if err != nil {
		return err
	}
	base := filepath.Dir(out)
	a, err := cineforge.Relative(base, audio)
	if err != nil {
		return err
	}
	for i, p := range paths {
		paths[i], err = cineforge.Relative(base, p)
		if err != nil {
			return err
		}
	}
	t, err := cineforge.BuildTimeline(a, d, paths, c, cues)
	if err != nil {
		return err
	}
	return cineforge.SaveJSON(out, t)
}

func runRender(ctx context.Context, args []string) error {
	f := flag.NewFlagSet("render", flag.ContinueOnError)
	timeline := f.String("timeline", "timeline.json", "timeline JSON")
	out := f.String("out", "video.mp4", "new output MP4")
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 {
		return fmt.Errorf("unexpected arguments")
	}
	var t cineforge.Timeline
	if err := cineforge.LoadJSON(*timeline, &t); err != nil {
		return err
	}
	return cineforge.Render(ctx, t, filepath.Dir(*timeline), *out)
}
