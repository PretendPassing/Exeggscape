# Publishing Exeggscape on GitHub

This is the beginner friendly release path for Exeggscape v0.8.6 Alpha.

## Before publishing

Confirm these items first:

1. Run the release EXE on Windows.
2. Confirm Ball only hides the Rules selector.
3. Confirm Bait plus Rock shows the Rules selector.
4. Confirm Advanced Options contains Maximum advances, Minimum safe cluster, and Number of results.
5. Confirm the Chansey Bait plus Rock and Nidorino Ball only screenshots were captured from the exact release EXE and match its visible labels.
6. Confirm that the MIT `LICENSE` file is included.
7. Confirm the Discord invite and `PretendPassing` GitHub profile links work.

## Create and upload the private review repository

The easiest route for the first release is GitHub Desktop. Do not create a second empty repository on the GitHub website first.

1. Install GitHub Desktop from `https://desktop.github.com/` and sign in.
2. Extract the prepared GitHub source ZIP.
3. In GitHub Desktop, choose `File`, then `Add local repository`.
4. Select the extracted Exeggscape folder.
5. If GitHub Desktop says it is not yet a Git repository, choose the offered repository creation action for that folder.
6. Commit all prepared source files with the message `Exeggscape v0.8.6 Alpha`.
7. Choose `Publish repository`.
8. Set the owner to `PretendPassing` and the repository name to `Exeggscape`.
9. Keep the repository private for the first upload and publish it.

GitHub's official GitHub Desktop instructions are at `https://docs.github.com/en/desktop/adding-and-cloning-repositories/adding-a-repository-from-your-local-computer-to-github-desktop`.

An alternative command line route is documented by GitHub at `https://docs.github.com/en/migrations/importing-source-code/using-the-command-line-to-import-source-code/adding-locally-hosted-code-to-github`.

## Verify screenshots

The review source contains the supplied example captures:

- `docs/images/exeggscape-ball-only.png`
- `docs/images/exeggscape-bait-rock.png`

After the final EXE is built, confirm that its visible labels still match both captures. Recapture them if the final interface differs. Then confirm that both images render correctly in the main README before making the repository public or publishing the release.

## Review before making the repository public

Open the private repository at `https://github.com/PretendPassing/Exeggscape` and confirm:

1. The README renders correctly.
2. Both screenshots are visible and correctly labelled.
3. The MIT licence is detected.
4. The Discord invite and documentation links work.
5. No EXE, ROM, save file, personal test data or unrelated file is committed.

Only after this review should the repository visibility be changed from Private to Public.

## Create the alpha release

1. Open the repository on GitHub.
2. Select `Releases`.
3. Select `Draft a new release`.
4. Create the tag `v0.8.6-alpha` from the main branch.
5. Set the title to `Exeggscape v0.8.6 Alpha`.
6. Paste the contents of `RELEASE_NOTES_v0.8.6-alpha.md`.
7. Upload the three assets listed in `docs/GITHUB_METADATA.md`.
8. Enable the prerelease checkbox because this is an alpha.
9. Save the release as a draft.
10. Download the attached assets from the draft and compare their SHA256 values with `SHA256SUMS.txt`.
11. Check the title, tag, notes and filenames one final time.
12. Publish the release manually only after every check passes.

GitHub documents release creation and binary attachments at `https://docs.github.com/en/repositories/releasing-projects-on-github/managing-releases-in-a-repository`.

## What belongs where

| Item | Repository source | Release download |
| --- | --- | --- |
| Go source | Yes | Included in source ZIP |
| README and guide | Yes | Included in source ZIP |
| Screenshots | Yes | Included in source ZIP |
| Compiled EXE | No | Yes, inside release ZIP |
| SHA256 checksums | Optional | Yes |
| Crash logs or personal test saves | No | No |

Large compiled binaries should be distributed as release assets rather than committed to the source history.
