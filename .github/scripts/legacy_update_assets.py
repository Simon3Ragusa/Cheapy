import copy
import shutil
import sys
import zipfile
from pathlib import Path

out = Path(sys.argv[1])
shutil.copyfile(out / "Cheapy-windows.exe", out / "FinanceTracker-windows.exe")

# The old Mac updater expects this outer bundle name. Leave the signed
# contents, executable name, file permissions and ZIP metadata intact.
with zipfile.ZipFile(out / "Cheapy-mac.zip") as source, zipfile.ZipFile(
    out / "FinanceTracker-mac.zip", "w"
) as legacy:
    for entry in source.infolist():
        renamed = copy.copy(entry)
        renamed.filename = entry.filename.replace("Cheapy.app/", "FinanceTracker.app/", 1)
        with source.open(entry) as src, legacy.open(renamed, "w") as dst:
            shutil.copyfileobj(src, dst)
