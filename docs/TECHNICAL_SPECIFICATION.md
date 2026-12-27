# CineForge AI — Technical specification

## Scope and architecture
Phase 0 initializes contracts, CI and directory layout. Phase 1 is an offline CPU-first proof of concept: Go CLI → FFprobe ingestion → frame timeline → per-shot bounded FFmpeg render → concat/AAC mix and optional libass subtitles → FFprobe quality gate → exclusive publication. Python Faster-Whisper is optional. The main branch remains foundation-only until the feature PR is reviewed.

### CLI contracts
- `doctor`: verify the system FFmpeg and FFprobe executables at their fixed Linux package locations.
- `plan --audio FILE --images DIR --out NEW.json [--config FILE] [--transcript FILE]`: inspect narration and list still images lexically, generate deterministic timeline.
- `render --timeline FILE --out NEW.mp4`: validate timeline and referenced media, render to a temporary sibling directory, verify result, publish without overwrite.

### Timeline v1
JSON fields: version=1, audio (relative to manifest or absolute), audio_seconds, frames (ceil(audio_seconds × fps)), config, shots, optional captions. Shot fields: image, start_frame, end_frame, motion. Half-open contiguous intervals cover [0,frames); no gaps/overlaps. Motion choices static/push-in/pull-out/pan-left/pan-right. Caption segments are `{start,end,text}` in seconds; non-overlapping, within narration. Strict decoder rejects unknown fields. The optional transcription script also writes separate word-timestamp JSON. Manual scene edits are supported; semantic AI ranking is not implemented.

### Rendering constraints
Default profile 1280×720, 24 FPS, 8-second shot target, 10-second maximum chunk, 1 encoder thread, CRF20. Config bounded to 12–30 fps, dimensions ≤1920 with even sizes, up to 4 threads, 2-hour audio. Preserve original narration timeline, calculate zoom progress globally per shot across chunks, use letterbox for aspect ratio, x264 yuv420p and AAC. Chunks sequentially rendered with fixed safe names, concat demuxer explicit durations; optional final caption burn-in with Noto Sans Devanagari. Validate video dimensions/frame count and audio/video duration within 100 ms of planned runtime. This is not perceptual synchronization or caption correctness validation. Atomic exclusive hard-link publication requires a filesystem supporting hard links; no overwrite. Temporary files cleaned on normal failure. No resume or cache, disk/RAM guarantee, or auto-retry yet.

### Security
Local CLI only, no network calls except optional model download on Python invocation. Paths are local user-authorized media; do not expose CLI as a multi-tenant service. Execute subprocesses with argument lists, fixed absolute Linux system executable paths (`/usr/bin/ffmpeg` and `/usr/bin/ffprobe`, not PATH lookup), and bounded config; keep generated concat entries internal. The system binaries must be managed by the administrator and not group- or world-writable. Custom binary locations are not supported in this MVP. FFmpeg treats media as untrusted; use updated binaries. Do not commit inputs/outputs or secrets. Paid APIs disabled by absence of adapters.

### Tests and phase gates
Unit tests: frame rounding, gap rejection, captions, exclusive output; real FFmpeg integration: synthetic silent 2.125-second WAV, image, chunk boundaries, Hindi captions, output validation and no-overwrite. Python tests validate transcript conversion without ML install. CI runs Go vet/test/build plus Python tests. Manual gate: compare same 60-second audio + images with SyncShot; review pacing, captions and visual quality, record runtime/RSS. Next qualify 15-minute real media on 12 GiB machine. No claim of improved reach until audience analytics support it.

## Roadmap (not implemented)
1. Phase 2: visual presets, genuine layered parallax, caption keyword highlighting; optional Remotion renderer for rich graphics, sound design using licensed/original sources.
2. Phase 3: semantic storyboard from timestamped transcript, character reference profiles, asset matching and optional external image/video models (explicit budget/approval). Schema validation and deterministic fallbacks.
3. Phase 4: Go API, SQLite jobs/checkpoints, React timeline studio, SSE progress, content-addressed chunk cache, resumable jobs, cancellation and disk preflight.
4. Phase 5: candidate highlight scoring, vertical smart reframing, thumbnail/SEO package, opt-in YouTube analytics feedback. Never promise reach or ranking.
5. Phase 6: benchmark CPU vs GPU, concurrency and memory profiles, portability, release packaging; confirm licenses for all dependencies and models before distribution.
