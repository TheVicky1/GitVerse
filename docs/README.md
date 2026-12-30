# GitVerse Technical & Contributor Documentation

Welcome to the internal engineering documentation for **GitVerse** - the GitHub achievement intelligence platform.

This directory contains in-depth architectural specifications, development procedures, data models, and community guidelines for developers and open-source contributors.

---

## 📚 Document Index

* [**Complete Technical Index**](INDEX.md) — Complete directory of all 55+ technical, playbook, and contributor guides.
* [**CLI Reference**](CLI_REFERENCE.md) — Flags (`--badge`, `--all`, `--json`, `--markdown`, `--no-color`, `--version`) and shell completions.
* [**Docker Container Guide**](DOCKER.md) & [**Docker Self-Hosting Quickstart**](guides/DOCKER_SELF_HOSTING_GUIDE.md) — Container build, Compose, and environment setup.

### 🌟 Getting Started & Contributing
* [**Beginner's Contribution Guide**](CONTRIBUTING-BEGINNERS.md) — Step-by-step zero-to-PR walkthrough for first-time open-source contributors.
* [**Open Issues Catalog (23 Open)**](GITHUB_BEGINNER_ISSUES.md) — Live breakdown of open issues across Docs, SEO, WebUI, Go CLI, and Testing.
* [**Static Site & Portfolio Integration Guide**](guides/PORTFOLIO_INTEGRATION_GUIDE.md) — Embed GitVerse achievements on HTML, React, Next.js and Astro portfolios.
* [**Windows Setup Guide**](CONTRIBUTING-WINDOWS.md) — Environment configuration, PowerShell commands, and tips for Windows developers.
* [**Windows Installation Guide**](setup/WINDOWS_POWERSHELL_INSTALLATION.md) & [**macOS/Linux Installation Guide**](setup/MACOS_LINUX_INSTALLATION.md) — Install the GitVerse CLI with Go or pre-built release binaries and configure PATH.
* [**Git Workflow**](GIT_WORKFLOW.md) — Conventional Commits, branch naming conventions, and pull request guidelines.
* [**Shell Completions Guide**](guides/SHELL_COMPLETIONS_GUIDE.md) — Installing and troubleshooting `gitverse completion` for Bash, Zsh, Fish, and PowerShell.
* [**Development Guide**](DEVELOPMENT.md) & [**Local Toolchain Guide**](guides/LOCAL_TOOLCHAIN_GUIDE.md) — Local preview server, Makefile targets, verify-all scripts, CLI compilation, and code structure.
* [**Local Development Server Guide**](setup/LOCAL_DEV_SERVER_GUIDE.md) — Running cmd/devserver on port 8787 with .env.local OAuth settings, plus the port 5173 Node preview server.

### 🏗️ Architecture & Engineering
* [**System Architecture**](ARCHITECTURE.md) — Dual-Engine architecture (Go CLI + Vercel Web), in-memory execution, and caching.
* [**Feature Inventory**](FEATURES.md) — Exhaustive catalog of all 15 achievements, 6 profile highlights, and tier formulas.
* [**Data Model & Provenance**](DATA_MODEL.md) — Data contracts, JSON schemas, and provenance categories (`official`, `calibrated`, `counted`).
* [**Reverse-Calibration & Provenance Model**](guides/REVERSE_CALIBRATION_AND_PROVENANCE.md) — Deep dive into Pull Shark, Starstruck, and Galaxy Brain calibration.
* [**Design System Specification**](DESIGN_SYSTEM.md) — Space Aurora luxury dark mode tokens, typography scale, and components.
* [**Security Architecture**](SECURITY.md) & [**OAuth PKCE Flow Guide**](auth/GITHUB_OAUTH_PKCE_GUIDE.md) — Zero-retention model, ephemeral OAuth token handling, and immediate revocation.
* [**Technical SEO, Structured Data & Search Indexing Guide**](guides/TECHNICAL_SEO_GUIDE.md) - Static generation, crawl control, JSON-LD structured data and SEO verification.
* [**Static Site Generator (`cmd/gendocs`) & Golden Tests Guide**](guides/GENDOCS_ARCHITECTURE_GUIDE.md) — How `cmd/gendocs` builds `site/`, `vercel.json`, the Atom feed, sitemap and README tables, and how to update golden files in `web/testdata/`.
* [**Finishing Touch Guide**](guides/FINISHING_TOUCH_GUIDE.md) — Finishing Touch tiers (1 · 4 · 16 · 32), UI quality PR handbook and how GitVerse tracks the official-only badge.

### 🚀 Operations & Quality Assurance
* [**Testing Strategy**](TESTING.md) & [**WebUI JavaScript Testing Guide**](guides/WEBUI_TESTING_GUIDE.md) — Unit testing layers, zero-dependency `node:test` frontend tests, and VM fake DOM harnesses.
* [**Canary & Fixtures Guide**](guides/CANARY_AND_FIXTURES_GUIDE.md) — Weekly canary test suites and gzipped HTML fixtures.
* [**Release Management**](RELEASE_MANAGEMENT.md) — Semantic Versioning policy, tag governance (`v1.0`–`v1.3`), and release checklists.
* [**Product Roadmap**](ROADMAP.md) — Verified milestone implementation and future platform enhancements.
* [**Troubleshooting Runbook**](TROUBLESHOOTING.md) & [**Auth Troubleshooting**](TROUBLESHOOTING_AUTH.md) — Rate limits, token scopes, and build fixes.
* [**GitHub Metadata**](GITHUB_METADATA.md) — Repository topics, description, social preview, and discovery taxonomy.

---

## ⚡ Quick Reference

```bash
# Start the local preview server with instant hot-reload
node scripts/serve-preview.cjs

# Run Go and frontend test suites
go test ./...
node --test internal/webui/jstest/*.test.mjs

# Build the CLI application
go build -o gitverse ./cmd/gitverse
```
