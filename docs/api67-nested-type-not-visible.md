# Nested type visibility model

Apex rejects a reference to a hidden nested type with
`Type is not visible: <Outer.Inner>`. This note states the rule as Glade
models it and where the native rows come from.

Paths starting with N are under
`internal/apextest/testdata/conformance/nested_type_visibility`. Line numbers
count the header.

## Rule

The compile error applies when all of these hold:

1. The reference names a nested class, enum or interface of a source
   top-level class in the project.
2. The nested type has neither `public` nor `global`. Default access counts
   as private.
3. The referencing code is outside that top-level class.
4. The nested type is not `@TestVisible`, or the referencing class is not
   `@IsTest`.

The message spells the type in its declared case. In a namespaced org it
adds the project namespace prefix. A generic wrapper stays in the text, as
in `List<V035Vis.Pv>`. The rule holds at every captured API, 50.0 through
68.0, in a plain org and a namespace owner org. It covers anonymous Apex,
named classes and `@IsTest` classes. `Type.forName` never finds a hidden
nested type. That is a lookup result, not this compile error.

    NATIVE nested-type-not-visible N/org.tsv:281 named 67.0 (default access)
    NATIVE nested-type-not-visible N/org.tsv:283 named 67.0 (private)
    NATIVE nested-type-not-visible N/org.tsv:285 named 67.0 (@TestVisible, non-test class)
    NATIVE nested-type-not-visible N/org.tsv:300 named 67.0 (@IsTest; lines 4-5 compile)
    NATIVE nested-type-not-visible N/org.tsv:325 named 67.0 (public nested compiles)
    NATIVE nested-type-not-visible N/org.tsv:112 named 67.0 (namespace prefix)
    NATIVE nested-type-not-visible N/org.tsv:256 anonymous 67.0
    NATIVE nested-type-not-visible N/org.tsv:365 named 50.0
    NATIVE nested-type-not-visible N/org.tsv:1709 named 68.0

Code: `internal/sema/nested_type_visibility.go`.

## Project test runs

A native deploy that includes an invalid class fails as a whole. The Glade
test runner uses the dependency-scoped compile gate instead. Each class with
its own error is excluded with its first native error. Unrelated tests still
run. This branch keeps that gate policy unchanged, because the gate has its
own captured rows. The test runner route is pinned by
`TestNestedTypeVisibilityProjectRunNativeConformance`.

## Merge-base cells

No native row covers these cells. Each keeps its merge-base result, pinned
by `TestNestedTypeVisibilityUncapturedOriginsKeepMergeBase` or the
project-run test:

- a trigger body, a `with sharing` class, and a `System.runAs` block that
  reference a hidden nested type: rejected with the same message;
- a `@TestVisible` nested type used inside `System.runAs` in an `@IsTest`
  class: compiles and runs;
- a plain-org reference spelled with an unregistered namespace prefix (W14):
  `Invalid type`.
