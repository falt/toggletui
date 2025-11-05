# Publishing Guide for ToggleTUI

This guide explains how to publish ToggleTUI so others can install it easily.

## Prerequisites

1. GitHub account
2. Go installed
3. Git initialized in the project

## Step 1: Create GitHub Repository

```bash
# Initialize git if not already done
git init

# Add all files
git add .
git commit -m "Initial commit: ToggleTUI v1.0.0"

# Create repository on GitHub (https://github.com/new)
# Name it: toggletui

# Add remote and push
git remote add origin https://github.com/falt/toggletui.git
git branch -M main
git push -u origin main
```

## Step 2: Create a Git Tag

```bash
# Create and push a version tag
git tag -a v1.0.0 -m "Release v1.0.0"
git push origin v1.0.0
```

## Step 3: Users Can Install

Once published, users can install with:

### Option A: Using go install
```bash
go install github.com/falt/toggletui@latest
```

### Option B: Using go install with specific version
```bash
go install github.com/falt/toggletui@v1.0.0
```

### Option C: Build from source
```bash
git clone https://github.com/falt/toggletui.git
cd toggletui
go build -o toggletui
./toggletui
```

## Step 4: Create GitHub Release (Optional but recommended)

### Manual Method:
1. Go to https://github.com/falt/toggletui/releases
2. Click "Create a new release"
3. Choose tag: v1.0.0
4. Title: "ToggleTUI v1.0.0"
5. Description: Copy from CHANGELOG or write release notes
6. Upload pre-built binaries (optional)

### Automated Method with GoReleaser:

```bash
# Install goreleaser
brew install goreleaser

# Create release
goreleaser release --clean
```

## Step 5: Update README

Make sure the GitHub URLs in README.md are correct:
- Installation instructions
- Issues page
- Release page

## Version Updates

When releasing a new version:

```bash
# Make your changes
git add .
git commit -m "feat: add new feature"

# Create new tag
git tag -a v1.1.0 -m "Release v1.1.0"
git push origin main
git push origin v1.1.0
```

Users can update with:
```bash
go install github.com/falt/toggletui@latest
```

## Alternative: Homebrew (Advanced)

For easier installation on macOS/Linux, you can create a Homebrew formula:

1. Create a tap repository: `homebrew-toggletui`
2. Add a formula file
3. Users install with: `brew install andreasfalt/toggletui/toggletui`

This is more advanced but provides better user experience.

## Alternative: Install Script (Simple)

Create a simple install script that users can run:

```bash
curl -sf https://raw.githubusercontent.com/andreasfalt/toggletui/main/install.sh | sh
```

The install.sh would:
1. Detect OS and architecture
2. Download appropriate binary from releases
3. Install to /usr/local/bin or ~/.local/bin
4. Run setup for API token

## Distribution Checklist

- [ ] Repository is public on GitHub
- [ ] README.md has correct URLs
- [ ] LICENSE file exists
- [ ] .gitignore excludes sensitive files (.env, token files)
- [ ] Version tag created
- [ ] GitHub release created (optional)
- [ ] Pre-built binaries uploaded (optional)
- [ ] Installation instructions tested
- [ ] API token setup works for new users

## Security Note

Make sure to:
- Never commit API tokens or .env files
- .gitignore includes: `.env`, `token`, `*.env`
- Config files are created with chmod 600
- README warns users about token security

## Support

After publishing:
- Monitor GitHub Issues
- Respond to user questions
- Accept pull requests
- Keep dependencies updated
- Release bug fixes promptly
