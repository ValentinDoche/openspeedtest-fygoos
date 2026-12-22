"""Replace the README images with those taken on FygoOS.

  readme_images.py <folder of new images> <version>

Only the images the README already has: docs/screenshots/<name>[-<version>].png.
The version in the name keeps browsers and GitHub from showing the old image.
"""
import pathlib
import re
import shutil
import sys

new, version = pathlib.Path(sys.argv[1]), sys.argv[2]
readme = pathlib.Path("README.md")
text = readme.read_text(encoding="utf-8")
for image in sorted(new.glob("*.png")):
    for old in pathlib.Path("docs/screenshots").glob("*.png"):
        if re.fullmatch(re.escape(image.stem) + r"(-\d.*)?", old.stem):
            name = f"{image.stem}-{version}.png"
            text = text.replace(f"docs/screenshots/{old.name}", f"docs/screenshots/{name}")
            old.unlink()
            shutil.copy(image, old.with_name(name))
            print(old.name, "->", name)
            break
readme.write_text(text, encoding="utf-8", newline="\n")
