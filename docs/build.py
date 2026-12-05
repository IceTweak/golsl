"""Build golsl documentation into docs/_build."""

import argparse
import os
from pathlib import Path
import subprocess
import sys
from typing import Final

LANGUAGES: Final = ("en", "ru", "zh_CN")
DOCS: Final = Path(__file__).resolve().parent


def main() -> int:
    """Build the requested languages and report any failure."""
    parser = argparse.ArgumentParser(description=__doc__)
    selection = parser.add_mutually_exclusive_group()
    selection.add_argument("--all", action="store_true", help="build all three languages")
    selection.add_argument("--language", choices=LANGUAGES, default="en")
    parser.add_argument("--strict", action="store_true", help="fail on Sphinx warnings")
    args = parser.parse_args()

    failed = False
    languages = LANGUAGES if args.all else (args.language,)
    for language in languages:
        print(f"Building {language} documentation", flush=True)
        result = subprocess.run(
            [
                sys.executable,
                "-m",
                "sphinx",
                "-b",
                "html",
                *(["-W", "-n"] if args.strict else []),
                str(DOCS),
                str(DOCS / "_build" / language),
            ],
            env={**os.environ, "DOCS_LANGUAGE": language},
            check=False,
        )
        failed = failed or result.returncode != 0
    return int(failed)


if __name__ == "__main__":
    sys.exit(main())
