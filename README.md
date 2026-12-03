# Arran Ubels — résumé

[Download the latest published résumé (PDF release assets)](https://github.com/arran4/resume/releases/latest) · [Previous releases](https://github.com/arran4/resume/releases) · [GitHub Pages](https://arran4.github.io/)

![Résumé preview](assets/resume-preview.png)

## Build locally

Install [Typst](https://typst.app/docs/install/) (CI uses 0.15.1), then run from the repository root:

```sh
./build.sh
```

The script produces `resume.pdf`, per-page PNGs and a preview image. It uses the bundled fonts and derives `SOURCE_DATE_EPOCH` from the last commit affecting `resume.typ`, unless explicitly supplied. The first build requires network access to retrieve the versioned Typst package declared in the source.

The [CI workflow](.github/workflows/ci.yaml) defines the build and release process. Published versions are identified by Git tags.

## Licence

The résumé source is available for reference only; see [LICENSE](LICENSE). Suggestions are welcome via [issues](https://github.com/arran4/resume/issues).
