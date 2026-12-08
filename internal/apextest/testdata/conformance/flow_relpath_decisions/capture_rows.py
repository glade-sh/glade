"""Write relationship-path fixture rows from capture.sh's anonymous org.tsv."""

import csv
import re
import sys


def observations(row):
    api, key = row["api"], row["id"]
    if (row["route"], row["compiled"].lower(), row["success"].lower(),
            row["class_api"], row["residue"]) != ("anonymous", "true", "false", api, "0"):
        raise ValueError(f"{api}/{key}: expected the versioned, rolled-back probe")

    # capture.sh has already escaped embedded newlines. Remove only the literal
    # space and error ID matched by normalizeFlowRelPathRow in the Go replay.
    message = re.sub(r" Error ID: [0-9]+-[0-9]+ \(-?[0-9]+\)", "", row["outcome"])
    message = re.sub(r"\b0[A-Za-z0-9]{14}(?:[A-Za-z0-9]{3})?\b", "<ID>", message)
    message = re.sub(r"<a href='[^']*'>(SOAP API Developer Guide)</a>", r"\1", message)
    envelope = r"System.AssertException: Assertion Failed: ROWS\n"
    if not message.startswith(envelope) or message.count(r"\nOther|") != 1:
        raise ValueError(f"{api}/{key}: missing Customer/Other assertion")
    customer, other = message[len(envelope):].split(r"\nOther|")
    if not customer.startswith(f"Customer|{key}|") or not other.startswith(f"{key}|"):
        raise ValueError(f"{api}/{key}: unexpected observation key")
    return [(api, "anonymous", key, customer), (api, "anonymous", key, "Other|" + other)]


if __name__ == "__main__":
    with open(sys.argv[1], encoding="utf-8", newline="") as source:
        reader = csv.DictReader(source, delimiter="\t", quoting=csv.QUOTE_NONE)
        for capture in reader:
            for observation in observations(capture):
                print("\t".join(observation))
