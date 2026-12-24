"""Read the latest execution of each job from paginated Actions results."""
import json
import os
import subprocess
import sys
import time

# Seconds to wait before each further try of a read that broke off.
RETRY_WAITS = (2, 8, 20)


def artifact_identity(directory):
    identity = json.loads((directory / 'identity.json').read_text())
    shard, attempt = identity['shard'], identity['attempt']
    if identity.keys() != {'shard', 'attempt'} or type(shard) is not int or type(attempt) is not int or attempt < 1:
        raise ValueError('invalid worker identity in ' + directory.name)
    return shard, attempt


def read_api(endpoint):
    """Read all pages of an endpoint. A broken off read is repeated, the last failure is raised."""
    for wait in (*RETRY_WAITS, None):
        try:
            return json.loads(subprocess.check_output(["gh", "api", "--paginate", "--slurp", endpoint]))
        except (subprocess.CalledProcessError, ValueError) as error:
            if wait is None:
                raise
            print(f"[ci] {endpoint}: {error}; next try in {wait} s", file=sys.stderr)
            time.sleep(wait)


def fetch_job_pages():
    run = f"repos/{os.environ['GITHUB_REPOSITORY']}/actions/runs/{os.environ['GITHUB_RUN_ID']}"
    current_attempt = int(os.environ["GITHUB_RUN_ATTEMPT"])
    for attempt in range(1, current_attempt + 1):
        endpoint = f"{run}/attempts/{attempt}/jobs?per_page=100"
        pages = read_api(endpoint)
        if not isinstance(pages, list) or not pages:
            raise ValueError(f"missing Actions job pages for attempt {attempt}")
        for page in pages:
            yield {**page, "attempt": attempt}


def latest_jobs(path):
    with open(path, encoding="utf-8") as source:
        pages = json.load(source)
    if not isinstance(pages, list) or not pages:
        raise ValueError("missing Actions job pages")
    jobs = []
    latest_attempts = {}
    for page in pages:
        if not isinstance(page, dict) or not isinstance(page.get("jobs"), list):
            raise ValueError("invalid Actions job page")
        attempt = page.get("attempt")
        if type(attempt) is not int or attempt < 1:
            raise ValueError("invalid Actions job page attempt")
        for job in page["jobs"]:
            if not isinstance(job, dict) or not isinstance(job.get("name"), str):
                raise ValueError("invalid Actions job")
            name = job["name"]
            jobs.append((name, attempt, job))
            latest_attempts[name] = max(attempt, latest_attempts.get(name, 0))

    # A targeted rerun omits untouched jobs. Even an incomplete rerun
    # supersedes the same job's earlier execution.
    for name, attempt, job in jobs:
        if attempt == latest_attempts[name]:
            yield name, attempt, job


def latest_worker_artifacts(candidates, input_path, expected, jobs_path):
    latest_attempts = {name: attempt for name, attempt, _ in latest_jobs(jobs_path)}
    latest = {}
    for shard, attempt, directory in candidates:
        if shard not in expected:
            raise ValueError(f'unplanned worker {shard}')
        latest_attempt = latest_attempts.get(f'pr-tests ({shard})', 0)
        if attempt < 1 or attempt > latest_attempt:
            raise ValueError(f'no matching worker execution for shard {shard}, attempt {attempt}')
        if attempt < latest_attempt:
            continue
        if directory != input_path and artifact_identity(directory) != (shard, attempt):
            raise ValueError(f'worker {shard} identity mismatch')
        if shard in latest:
            raise ValueError(f'duplicate artifact for worker {shard}')
        latest[shard] = directory
    return latest


if __name__ == "__main__":
    pages = list(fetch_job_pages())
    with open(sys.argv[1], "w", encoding="utf-8") as destination:
        json.dump(pages, destination)
