# Creating a Release

This repository is configured to automatically build and publish releases using GitHub Actions and GoReleaser.

## How to Create a Release

### Option 1: Using Git Tags (Recommended)

1. Ensure all changes are committed and pushed to the main branch
2. Create an annotated tag with the version number:
   ```bash
   git tag -a v1.0.0 -m "Release v1.0.0"
   ```
3. Push the tag to GitHub:
   ```bash
   git push origin v1.0.0
   ```
4. The release workflow will automatically:
   - Run tests
   - Build binaries for multiple platforms (Linux, macOS, Windows)
   - Build for multiple architectures (amd64, arm64)
   - Create a GitHub release
   - Upload the binaries as release assets
   - Generate checksums
   - Create a changelog

### Option 2: Using GitHub CLI

```bash
gh release create v1.0.0 --title "v1.0.0" --notes "Release v1.0.0"
```

### Option 3: Using the Create Release Tag Workflow

1. Go to Actions → Create Release Tag workflow
2. Click "Run workflow"
3. Enter the version (e.g., v1.0.0)
4. Click "Run workflow"

This will create the tag and trigger the release workflow automatically.

## Release Assets

Each release will include:
- `tuiping_<version>_Linux_x86_64.tar.gz` - Linux AMD64 binary
- `tuiping_<version>_Linux_arm64.tar.gz` - Linux ARM64 binary
- `tuiping_<version>_Darwin_x86_64.tar.gz` - macOS AMD64 binary
- `tuiping_<version>_Darwin_arm64.tar.gz` - macOS ARM64 binary
- `tuiping_<version>_Windows_x86_64.zip` - Windows AMD64 binary
- `tuiping_<version>_Windows_arm64.zip` - Windows ARM64 binary
- `checksums.txt` - SHA256 checksums for all binaries
- LICENSE and README.md files included in each archive

## Versioning

This project follows [Semantic Versioning](https://semver.org/):
- MAJOR version for incompatible API changes
- MINOR version for backwards-compatible functionality additions
- PATCH version for backwards-compatible bug fixes

## Testing Releases Locally

To test the release process without publishing:

```bash
goreleaser release --snapshot --clean
```

This will create a `dist/` directory with all the release artifacts.
