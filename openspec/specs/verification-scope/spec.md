# verification-scope Specification

## Purpose

Keep failures tied to a defect in a HoloMUSH product, tool or operational decision.

## Requirements

### Requirement: Tests exercise behavior that HoloMUSH owns

A test MUST expose a specific regression in project behavior or policy. It MUST NOT establish coverage by inspecting another test, a helper, a fixture or a citation. A test MUST NOT exercise a dependency solely to prove its documented behavior.

#### Scenario: A test moves

- **WHEN** a contributor renames a test without changing its assertions or any project behavior
- **THEN** no test fails because it expects the former name or counts declarations

#### Scenario: A dependency rejects an input

- **WHEN** an external command fails during a HoloMUSH operation
- **THEN** a test may assert the project response, such as stopping publication, without duplicating the external command's parser tests

### Requirement: Prose changes do not break tests

Tests MUST NOT require phrases, headings or examples in documentation. Project tools MAY validate machine-readable inputs, rendered links and generated output. A reviewer MUST assess the accuracy of prose.

#### Scenario: A guide is reworded

- **WHEN** a contributor rephrases an explanation without changing a link, structured input or product
- **THEN** no test fails because the former sentence is missing

#### Scenario: The project emits a broken site

- **WHEN** the site generator leaves an internal link without a destination
- **THEN** the link validation step still reports the missing destination
