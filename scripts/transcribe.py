#!/usr/bin/env python3
"""Optional local CPU transcription. No paid providers. Model download may need network."""
import argparse
import json
from pathlib import Path


def convert(segments):
    cues = []
    words = []
    for seg in segments:
        if seg.end > seg.start and seg.text.strip():
            cues.append({"start": seg.start, "end": seg.end, "text": seg.text.strip()})
        for word in seg.words or []:
            words.append({"start": word.start, "end": word.end, "word": word.word})
    return {"segments": cues}, {"words": words}


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--audio", required=True, type=Path)
    p.add_argument("--out", required=True, type=Path)
    p.add_argument("--words-out", type=Path)
    p.add_argument("--language", default="hi")
    p.add_argument("--model", choices=["tiny", "base", "small"], default="base")
    a = p.parse_args()
    if not a.audio.is_file():
        p.error("audio must be a local file")
    if a.out.exists() or (a.words_out and (a.words_out.exists() or a.words_out.resolve() == a.out.resolve())):
        p.error("output files must be new and distinct")
    from faster_whisper import WhisperModel
    model = WhisperModel(a.model, device="cpu", compute_type="int8", cpu_threads=2, num_workers=1)
    segments, _ = model.transcribe(str(a.audio), language=a.language, word_timestamps=True, vad_filter=True)
    cues, words = convert(segments)
    with a.out.open("x", encoding="utf-8") as f:
        json.dump(cues, f, ensure_ascii=False, indent=2)
    if a.words_out:
        with a.words_out.open("x", encoding="utf-8") as f:
            json.dump(words, f, ensure_ascii=False, indent=2)


if __name__ == "__main__":
    main()
