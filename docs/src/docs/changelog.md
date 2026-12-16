# Changelog

All notable changes to this project will be documented in this file.

OpenPAQ follows the principles of [Semantic Versioning](https://semver.org/), using a versioning scheme in the format MAJOR.MINOR.PATCH (e.g., 2.1.3).

PATCH versions include backward-compatible bug fixes.

MINOR versions introduce new features in a backward-compatible manner.

MAJOR versions may introduce changes that are not backward-compatible.

Important:
With any major version update, breaking changes may occur that can affect the behavior, structure, or integration of OpenPAQ in your environment. It is strongly recommended to review the changelog and migration guide before upgrading to a new major version to ensure compatibility with your existing implementation.
<br><br>
---
## [5.3.2] - 2026-12-16
### Changed
- Unittests now use the same algorithm as productive code
### Security
- Dependencies update
---
## [5.3.0] - 2026-12-03
### Added
- Address normalization for Indonesia (ID)
- Address normalization for Ukraine (UA)
### Changed
- Improved address normalization for United States (US)
- Workflow for registering a new normalizer
### Security
- Dependencies update

---
## [5.2.7] - 2026-11-24
### Added
- Documentation for self-hosted Nominatim server
### Changed
- Empty Postal Codes are now returned for matching ([Issue 6](https://github.com/DENICeG/OpenPAQ/issues/6))
### Security
- Dependencies update

---
## [5.2.6] - 2026-11-16
### Added
- Security.md
- File Headers
### Security
- Dependencies update

---

## [5.2.5] - 2026-10-26
### Changed
- Handling for Danish cities adjusted for direction and district behavior
### Security
- Dependencies update

---

## [5.2.4] - 2026-10-01
### Added
- Added Build for arm64 docker (MACOS support)

---

## [5.2.3] - 2026-09-14
### Fixed
- Fixed Typo in Nominatim Part of documentation
### Security
- Dependencies update

---

## [5.2.2] - 2026-07-14
### Security
- Dependencies update

---

## [5.2.1] - 2026-07-14
### Security
- Dependencies update

---

## [5.2.0] - 2026-07-07
### Added
- Improved Austrian (AT) address matching: `IsolatedDwelling` is now also used as a street designation in addition to city.
- Improved Austrian (AT) address normalization: added expansion of abbreviation "wr." to "wiener".
- Redoc: updated script source url

---

## [5.1.0] - 2026-02-25
### Added
- Improved German address normalization. Detection of street abbreviation variations (straße, str., str)
- List matching similarity calculation does not consider the substring "straße" in order to avoid false positives.
- To give more flexibility in the new German list matching algorithm, a separate threshold has been added.   

---

## [5.0.15] - 2025-10-21
### Fixed
- Metrics have been published with wrong label

---

## [5.0.14] - 2025-10-20
### Fixed
- Error handling: unreachable Nominatim no longer returns HTTP 200 with false result values

---

## [5.0.13] - 2025-09-17
### Fixed
- Significant reduction in queries to Nominatim

---

## [5.0.12] - 2025-09-01
### Fixed
- Build Container Release for GitHub
- User Agent for Nominatim Request

---

## [5.0.10] - 2025-08-12
### Security
- Dependencies update

---

## [5.0.9] - 2025-07-11
### Changed
- Changed logo

---

## [5.0.8] - 2025-06-25
### Added
- Added changelog and reference for semantic versioning

---

## [5.0.7] - 2025-06-18
### Fixed
- Fixed documentation list visualisation 

---

## [5.0.6] - 2025-06-17
### Added 
- Added more context for documentation

### Fixed
- Typos in documentation

---

## [5.0.4] - 2025-06-04

### Fixed
- Fixed umlauts for Austrian (at) streets (ü,ä,ö and ß)

---

## [5.0.3] - 2025-05-16

### Fixed
- References for docker image fixed

---

## [5.0.2] - 2025-05-16

### Fixed

- CSS fixes for documentation

---

## [5.0.1] - 2025-05-15

### Removed
- Cache from documentation

---

## [5.0.1-rc3] - 2025-05-09

### Added
- Initial release of OpenPAQ.
- Basic documentation using MkDocs.

---

## Format

Each version entry follows this structure:

- **Added** – New features
- **Changed** – Changes to existing functionality
- **Deprecated** – Features soon to be removed
- **Removed** – Deprecated features now removed
- **Fixed** – Bug fixes
- **Security** – Security-related improvements

---

