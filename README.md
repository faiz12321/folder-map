# Folder Map for Windows x64

Folder Map turns a local folder into a visual map and a searchable reference you can save for later. It searches filenames and paths, not the text inside documents.

## Get started

1. Extract the ZIP to a local folder. Open `FolderMap.exe` from the extracted folder. No installer is needed.
2. Click **Choose folder**, pick a local folder, then click **Explore**. Use the map or search box to find a file.
3. To work with a file, select it and click **Open original**. Folder Map asks Windows to open eligible files in their associated app. Only open files you trust.
4. Click **Save guide** and choose a new `.html` filename. Open the saved guide in your browser to search it later, even offline. Folder Map does not overwrite an existing guide.

## What the guide keeps

The guide records filenames and paths, including the full path of the folder you scanned, along with scan time, folder counts and coverage. It does not store document contents or open originals. A guide is a snapshot: scan again to refresh it.

The HTML is not encrypted; the full path may include your Windows username. Save it outside shared or synced folders if you want to keep it on this PC.

## Local folder and file safety

Folder Map runs locally and uses Windows system libraries. It does not need an installer, Python, or a hosted service. No Microsoft binaries are bundled. No separate Visual C++ runtime is bundled.

Network and device paths, links and files identified as offline are skipped or refused. Some sync services can still show entries as ordinary local files. A scan can be partial when an item cannot be read, a limit is reached, or you cancel. Use it with a stable folder you trust. File-opening checks are not a sandbox.

## Windows testing and security warnings

The executable was tested on Windows Server 2022 x64 at 100% display scaling (96 DPI). Checks covered native local folder selection, scanning, filename and path search, saving a new guide through the native Save dialog, and opening a sample `.txt` file in Windows Notepad. The selected-file view and a 13-match results list were checked at 990 × 671 and 842 × 585 app client sizes. The results test used Next and Previous and verified that resizing preserved the current page. The exact HTML saved by Windows was reopened and searched offline in Chromium on Linux.

The Windows browser path, Windows 11, higher display scaling, screen readers, cloud-provider behavior, and associations other than the tested .txt-to-Notepad case have not been verified.

`FolderMap.exe` is unsigned. Windows or Microsoft Defender SmartScreen may warn about it or block it. Do not disable or bypass your security settings. Use only a download from a source you trust.

## License

Folder Map is licensed under the MIT License. See `LICENSE` and, in the Windows download, `GO-LICENSE.txt` for the Go notice. Folder Map is provided 'as is', without warranty. See LICENSE.
