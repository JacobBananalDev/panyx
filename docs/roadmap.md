# Panyx roadmap

**Mission:** Find the fault. Cut through the noise.

Panyx analyzes Go panic logs locally and presents readable stack summaries. It
complements debuggers rather than replacing them. The project prioritizes
privacy, clear output, and conservative analysis that does not claim a proven
root cause.

## Project direction

Future work should make panic-log analysis more useful in local development and
existing workflows without uploading logs or adding unnecessary runtime
dependencies. Preserve unfamiliar input and make uncertainty explicit as the
analysis evolves.

## Potential feature areas

These are areas to explore, not committed features or release promises:

- Structured JSON output for scripts and integrations.
- Grouping similar panic reports.
- Editor-friendly source navigation.
- Comparing goroutine snapshots or integrating profiling information, if users
  find those workflows valuable.

## Release planning

Use [GitHub Issues](https://github.com/JacobBananalDev/panyx/issues) for bugs,
feature requests, and technical discussion. Use
[milestones](https://github.com/JacobBananalDev/panyx/milestones) to organize
accepted work into planned releases. Release scope and timing depend on
maintainer prioritization and user feedback.
