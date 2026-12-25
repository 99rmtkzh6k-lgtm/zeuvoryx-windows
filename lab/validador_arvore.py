import hashlib
import json
import subprocess
from pathlib import Path


def git(*args):
    return subprocess.check_output(
        ["git", *args],
        text=True
    ).strip()


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


manifest = json.loads(
    Path("auditoria/manifesto_arvore.json")
    .read_text(encoding="utf-8")
)


def validate(node, files, protected_ok, evidence):
    return (
        node == "tree_gate"
        and protected_ok
        and evidence
        and set(files) == set(manifest["allowed_files"])
    )


def main():
    require(
        manifest["schema"] == 1,
        "Invalid manifest schema"
    )

    require(
        manifest["authorization"]["Leonardo"] is True,
        "Missing authorization"
    )

    require(
        git("rev-parse", "origin/main")
        == manifest["protected"]["main"],
        "MAIN changed"
    )

    require(
        git("rev-parse",
            "origin/lab-auditoria-cumulativa-327")
        == manifest["protected"][
            "lab-auditoria-cumulativa-327"
        ],
        "Original branch changed"
    )

    require(
        git("rev-parse", "HEAD:main.go")
        == manifest["protected"]["main_go_blob"],
        "main.go changed"
    )

    baseline = manifest["baseline"]

    require(
        subprocess.run(
            ["git", "merge-base", "--is-ancestor",
             baseline, "HEAD"]
        ).returncode == 0,
        "Invalid baseline"
    )

    files = git(
        "diff", "--name-only", baseline, "HEAD"
    ).splitlines()

    require(
        validate("tree_gate", files, True, True),
        "Unauthorized file or incomplete scope"
    )

    tests = {
        "authorized_scope":
            validate("tree_gate", files, True, True),

        "checkpoint_skip_blocked":
            not validate("patch_guard", files, True, True),

        "protected_file_blocked":
            not validate(
                "tree_gate",
                files + ["main.go"],
                True,
                True
            ),

        "protected_ref_blocked":
            not validate("tree_gate", files, False, True),

        "missing_evidence_blocked":
            not validate("tree_gate", files, True, False),

        "incomplete_scope_blocked":
            not validate("tree_gate", [], True, True)
    }

    report = {
        "commit": git("rev-parse", "HEAD"),
        "checkpoint": "tree_gate",
        "tests": tests,
        "result": "PASS" if all(tests.values()) else "FAIL",
        "sha256": {
            name: hashlib.sha256(
                Path(name).read_bytes()
            ).hexdigest()
            for name in files
        },
        "next_checkpoint": "patch_guard",
        "next_status": "pending_scope_validation"
    }

    Path("tree-gate-evidence.json").write_text(
        json.dumps(report, indent=2),
        encoding="utf-8"
    )

    print(json.dumps(report, indent=2))

    require(all(tests.values()), "Tree gate failed")


if __name__ == "__main__":
    main()
