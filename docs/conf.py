"""Sphinx settings shared by the three golsl documentation projects."""

import os
from typing import Final

_LANGUAGES: Final = {"en": "en", "ru": "ru", "zh-cn": "zh_CN"}

project = "golsl"
copyright = "2026 Roman Savoshchik"

requested_language = (
    os.environ.get("DOCS_LANGUAGE") or os.environ.get("READTHEDOCS_LANGUAGE") or "en"
)
language = _LANGUAGES[requested_language.strip().lower().replace("_", "-")]
root_doc = f"{language}/index"

extensions = ["myst_parser"]
exclude_patterns = [
    "releases/**",
    "_build",
    "_templates",
    "publishing.md",
    "research.md",
    "testing.md",
    *(directory for directory in _LANGUAGES.values() if directory != language),
]

html_theme = "furo"
templates_path = ["_templates"]
html_additional_pages = {"index": "language-index.html"}
