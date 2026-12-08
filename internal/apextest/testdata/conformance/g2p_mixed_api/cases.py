"""Build one mixed-version fixture for capture.sh (one saved test class per run API)."""

from pathlib import Path

HERE = Path(__file__).resolve().parent


def stage(package, api):
    run = int(api.split(".")[0])
    base = package / "main/default"
    classes = base / "classes"
    triggers = base / "triggers"
    classes.mkdir(parents=True)
    triggers.mkdir()

    def component(path, source, version):
        path.write_text(source)
        kind = "ApexTrigger" if path.suffix == ".trigger" else "ApexClass"
        path.with_name(path.name + "-meta.xml").write_text(
            f'<{kind} xmlns="http://soap.sforce.com/2006/04/metadata">'
            f'<apiVersion>{version}.0</apiVersion><status>Active</status></{kind}>\n')

    for name, offset in [("WeekdayFormat.cls", 6), ("WeekdayTrigger.trigger", 12), ("WeekdayJob.cls", 15)]:
        path = (triggers if name.endswith(".trigger") else classes) / name
        component(path, (HERE / name).read_text(), 50 + (run - 50 + offset) % 19)
    methods = []
    if run >= 62:
        template = (HERE / "FinalScope.cls.in").read_text()
        method = (HERE / "FinalMethod.apex.in").read_text().strip()
        for version in range(50, 62):
            name = f"FinalScope{version}"
            component(classes / (name + ".cls"), template.replace("VERSION", str(version)), version)
            methods.append(method.replace("VERSION", str(version)))
    observer = (HERE / "MixedObserver.cls.in").read_text()
    (classes / "MixedObserver.cls").write_text(observer.replace("// FINAL_METHODS", "\n".join(methods)))
    return "MixedObserver"
