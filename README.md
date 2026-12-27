# CineForge AI

Turn audio into cinematic stories. Local-first, CPU-friendly motion-comic video generation for narrated YouTube content.

**Phase 0/1 MVP:** Go CLI, ordered still-image timeline, frame-accurate motion, sequential FFmpeg chunks, optional Hindi caption burn-in and optional local Whisper. No API keys, GPU or paid service required. Not a complete AI movie generator yet.

## Requirements

- Go 1.22+ (the Go programming language), Linux system FFmpeg at `/usr/bin/ffmpeg` and FFprobe at `/usr/bin/ffprobe`. CineForge deliberately does not resolve these tools through PATH.
- FFmpeg built with libx264, AAC, zoompan and (for captions) libass; install Noto Sans Devanagari.
- Ubuntu: `sudo apt install ffmpeg fonts-noto-core` (system package locations). Other operating systems and custom binary locations are not supported by this MVP. Install Go 1.22+ using your preferred supported method.
- Python 3.10+ and faster-whisper only for optional transcription. First model download needs network.

## Quick start

```bash
mkdir -p inputs/images outputs
go run ./cmd/cineforge doctor
# Put narration.m4a in inputs/ and numbered PNG/JPEG/WebP files in inputs/images/.
go run ./cmd/cineforge plan --audio inputs/narration.m4a --images inputs/images --config configs/lite.json --out outputs/timeline.json
go run ./cmd/cineforge render --timeline outputs/timeline.json --out outputs/video.mp4
```

Images are sorted lexically (`001.png`, `002.png`); the baseline planner cycles through them, not semantic matching. Edit timeline shots and motion presets manually if desired. Paths in the timeline are relative to its directory (absolute paths also work). Shots are half-open integer frame intervals. Captions are optional, non-overlapping seconds. Outputs must not exist; use a new filename to retry. The output directory must exist. All render chunks are sequential and temporary, so enough disk space for chunks plus final MP4 is necessary. Cancellation cleans temporary files during normal process exit; forced termination can leave `.cineforge-*` directories. No resumable cache yet.

## Hindi captions

Create `inputs/transcript.json` manually, or use optional local transcription:

```json
{"segments":[{"start":0.1,"end":2.0,"text":"नमस्ते दुनिया"}]}
```

```bash
python3 -m venv .venv
source .venv/bin/activate
pip install -r scripts/requirements-transcription.txt
python scripts/transcribe.py --audio inputs/narration.m4a --out inputs/transcript.json --words-out inputs/words.json --language hi --model base
go run ./cmd/cineforge plan --audio inputs/narration.m4a --images inputs/images --transcript inputs/transcript.json --out outputs/captioned-timeline.json
go run ./cmd/cineforge render --timeline outputs/captioned-timeline.json --out outputs/captioned.mp4
```

Review transcription and caption boundaries before rendering. Word timestamps are exported separately for future kinetic captions; the MVP uses segment captions. Existing narration is retained and encoded as AAC; no soundtrack is added. For vertical output, plan with `configs/vertical.json` (letterbox framing, not automatic smart Shorts). Default render is 720p/24fps, one FFmpeg process at a time, one encoding thread, chunks at most 10 seconds. Test a short video before attempting a long render on older laptops.

## Development

```bash
go test ./...
go vet ./...
python3 -m unittest discover -s scripts -p 'test_*.py'
```

See [Technical specification](docs/TECHNICAL_SPECIFICATION.md) and [AGENTS.md](AGENTS.md). No demonstrated retention uplift or validated 15-minute 12 GB laptop benchmark yet. Do not commit media, credentials, or unlicensed assets.
