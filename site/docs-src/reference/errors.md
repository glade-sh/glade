---
description: What each Glade error code means and what to do about it.
pageType: reference
canonicalTask: /help/
---

# Errors

Many Glade problems have a code. `glade explain <code>` knows four
of them: `GLADESEMA002`, `GLADESCHEMA001`, `GLADEPARSE000`, and
`GLADECLI001`. The other codes below are documented on this page only.
`glade explain` exits 1 with `unknown error code` for a code it does not
know, and with a usage line when no code is given.

```bash
glade explain GLADESEMA002
```

If it reports an unknown code, use the detailed guide on this page and rerun
the named local command. `glade explain` prints a `Docs:` link that ends in
the lowercase code; that link redirects to this page.

```text
GLADESEMA002 — unknown type

Why:
  Glade found an Apex type reference that is not present in local Apex,
  schema, or platform symbols.

Try:
  glade schema load --project .
  glade check --project .

Docs:
  https://glade.sh/guide/errors#gladesema002
```

## Common codes

| Code | Meaning | First command |
| --- | --- | --- |
| `APEXPARSE002` | Reserved Apex source identifier | `glade check --project .` |
| `APEXPARSE003` | Invalid Apex source identifier shape or length | `glade check --project .` |
| `GLADESEMA002` | Unknown Apex or metadata type | `glade schema load --project .` |
| `GLADESCHEMA001` | Local metadata schema load failed | `glade schema load --project .` |
| `GLADEPARSE000` | Apex source file could not be parsed | `glade parse force-app/main/default/classes` |
| `GLADECLI001` | Unknown command name | `glade help commands` |
| `GLADEAUTO001` | Unsupported workflow behavior (warning) | `glade check --project .` |
| `GLADEAUTO002` | Unsupported Flow behavior (warning) | `glade check --project .` |
| `GLADEAUTO003` | Automation file could not load and was skipped (warning) | `glade check --project .` |
| `GLADEAUTO004` | Invalid supported Flow definition (error) | `glade check --project .` |

Check output prints the code beside the diagnostic:

```text
force-app/main/default/classes/RefinementService.cls:2:3
error GLADESEMA002 method "latestInvoice" references unknown type "Invoice__c"
```

`APEXPARSE002` and `APEXPARSE003` are emitted by project parsing but are not
currently accepted by `glade explain`. Use the guidance below and rerun
`glade check`.

## APEXPARSE002

Glade found a case-insensitive Salesforce reserved word in a source identifier
context. Rename the declaration and rerun:

```bash
glade check --project .
```

Salesforce permits most reserved words as method names. See
[Apex language compatibility](/reference/apex-support#language) before
renaming a method.

## APEXPARSE003

Glade found an Apex source identifier with an invalid shape or length. Apex
source identifiers must start with an ASCII letter, use only ASCII letters,
digits, and underscores, contain no consecutive or trailing underscores, and
be no longer than 255 characters.

Schema and API names such as `Invoice__c` have a separate contract.

## GLADESEMA002

Glade found an Apex type reference that is not present in local Apex, schema, or platform symbols.

First run:

```bash
glade schema load --project .
glade check --project .
```

## GLADESCHEMA001

Glade could not load local Salesforce metadata for the project.

First run:

```bash
glade schema load --project .
glade check --project .
```

## GLADEPARSE000

Glade could not parse one of the Apex source files. Parse the class directory
to find the file, then rerun the check:

```bash
glade parse force-app/main/default/classes
glade check --project .
```

## GLADECLI001

The command name is not part of the Glade CLI or an installed plugin. List the
available commands and plugins:

```bash
glade help commands
glade plugins list
```

## Automation diagnostics

Warnings identify the workflow, Flow, or file that needs attention.

### GLADEAUTO001 {#gladeauto001}

Unsupported workflow behavior (warning).

### GLADEAUTO002 {#gladeauto002}

Unsupported Flow behavior (warning). A Process Builder process with scheduled
actions, Chatter actions, record creates, a recursion counter, an uncaptured
criterion operator or global reference, or a second active process on its object
stays unrun and reports this warning.

### GLADEAUTO003 {#gladeauto003}

An unreadable or malformed automation file is skipped (warning); other files still load.

### GLADEAUTO004 {#gladeauto004}

Invalid supported Flow definition (error), including invalid references within
its record-triggered subset. See [local Flow execution](/reference/apex-support#local-flow-execution).

## Recursive collection display

Displaying a List, Set, or Map that contains itself directly or through other
collections raises `UnsupportedFeature` with a message beginning
`Glade: cannot display a List, Set or Map that contains itself`.
This is a local crash guard, with native behavior uncaptured. It is not a
Salesforce exception contract and has no stable diagnostic code.
