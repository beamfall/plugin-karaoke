## ADDED Requirements
### Requirement: Karaoke track and singer recognition
The plugin SHALL normalize disc IDs to uppercase (reading a prefix that is not all capitals only for known labels), accept mixed-case sidecar extensions and preserve simultaneous lines for distinct singers.

#### Scenario: Simultaneous duet
- **WHEN** M: and F: lines share a timestamp
- **THEN** both lines appear with their respective singer assignments.
