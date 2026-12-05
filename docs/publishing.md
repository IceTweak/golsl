# Publish the documentation on Read the Docs

This repository contains three complete MyST Markdown trees and one Sphinx configuration. Read the Docs uses the repository's [version 2 configuration](../.readthedocs.yaml) with Ubuntu 24.04, Python 3.13, and warnings treated as errors. Rendering is independent of Go and liblsl.

## Verify locally

Run from the repository root using [uv](https://docs.astral.sh/uv/).

```sh
uv venv --python 3.13 .deps/docs-venv
uv pip install --python .deps/docs-venv/bin/python -r docs/requirements.txt
.deps/docs-venv/bin/python docs/build.py --all --strict
```

The entry pages are `docs/_build/en/index.html`, `docs/_build/ru/index.html`, and `docs/_build/zh_CN/index.html`. Each points to the selected language's overview. To render one language, use `docs/build.py --language ru --strict` with the same interpreter. Set `DOCS_LANGUAGE` when calling Sphinx directly.

## Add the projects

1. With the documentation files in the GitHub repository's default branch, sign in to [Read the Docs Community](https://app.readthedocs.org/). For automatic setup, connect GitHub and grant the Read the Docs GitHub App access to `IceTweak/golsl`. Automatic import requires repository admin access. A repository owner or organization admin may need to approve App access. Use the manual import and webhook setup from the official guide if automatic import is unavailable. [Project import](https://docs.readthedocs.com/platform/stable/intro/add-project.html) · [Git integration](https://docs.readthedocs.com/platform/stable/reference/git-integration.html)
2. Add the English parent project, proposed slug `golsl` if available. Add two distinct projects from the same repository and default branch for Russian and Simplified Chinese. Use proposed slugs `golsl-ru` and `golsl-zh-cn` if available. If the repository picker prevents reuse, choose **Configure manually** and supply the same HTTPS Git clone URL. Set the language of each project before building.
3. In the English project's **Translations** settings, add the Russian and Simplified Chinese projects. Translation projects share the same source branch and configuration. Read the Docs uses the project language to select the build and includes translations in its flyout. [Localization](https://docs.readthedocs.com/platform/stable/localization.html) · [Sphinx translation workflows](https://docs.readthedocs.com/platform/stable/guides/manage-translations-sphinx.html)
4. Build the `latest` version for all three projects. Confirm each build uses the intended Git revision and serves the correct overview, navigation, and language in the flyout. Follow the actual hosted URLs from the dashboard before adding them to the README. Check that pushes trigger builds for all three projects. Configure each manually imported project to receive events, or use a project-specific integration as described in the manual setup guide.

| Project language | `READTHEDOCS_LANGUAGE` | Sphinx language and source root |
| --- | --- | --- |
| English | `en` | `en`, `docs/en/index.md` |
| Russian | `ru` | `ru`, `docs/ru/index.md` |
| Simplified Chinese | `zh-cn` | `zh_CN`, `docs/zh_CN/index.md` |

`DOCS_LANGUAGE` takes precedence over `READTHEDOCS_LANGUAGE`. The configuration normalizes case, and accepts either `zh_CN` or `zh-cn`. Local builds default to English. Leave the override unset in Read the Docs so its per-project language controls the build. [Read the Docs build variables](https://docs.readthedocs.com/platform/stable/reference/environment-variables.html#envvar-READTHEDOCS_LANGUAGE)

An authorized Read the Docs session is required to create projects and link translations. GitHub repository access alone does not publish a Read the Docs site.

## Keep translations synchronized

Update pages under all three language directories together. Preserve matching filenames and navigation order so each translation has the equivalent topic. Use the same command, schema field names, and API examples across languages. Run the strict build before merging doc changes or updating pinned dependencies. The historical [research](research.md) and [test evidence](testing.md) remain in the repository. Generated HTML under `docs/_build/` stays local.
