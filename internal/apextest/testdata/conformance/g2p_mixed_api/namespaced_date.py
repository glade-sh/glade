"""Run on a scratch org with a linked namespace, using capture.sh."""

from pathlib import Path

REQUIRE_NAMESPACE = True


def stage(package, api):
    classes = package / "main/default/classes"
    classes.mkdir(parents=True)
    name = "DateNullObserver"
    source = Path(__file__).with_name(name + ".cls")
    (classes / source.name).write_text(source.read_text())
    return name
