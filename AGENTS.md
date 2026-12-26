# Agent instructions

- Work only in CineForge AI; never modify SyncShot. Feature branches and review PRs, no direct feature merges into main.
- Keep Phase 1 usable without cloud credentials, GPU, or paid APIs. Never trigger paid provider requests without explicit approval.
- Go standard library orchestration; Python CLI optional. Maintain timeline v1 frame invariants and user-owned asset paths. No shell interpolating user input.
- Keep assets local and ignored. Never commit secrets, user media, copyrighted soundtrack or model binaries.
- Validate nonempty input, bounded settings, stream metadata and no-overwrite final publication. Document format changes.
- Run go vet, go test (including FFmpeg integration), Python unit tests; report unavailable tools or skipped tests honestly. Validate real laptop workloads before performance claims.
- Keep phases independent; add tests for failures, invalid timeline, cancellation and synchronization before release.
