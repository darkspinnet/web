+++
title = "Fang troubleshooting"
description = "What Fang does, why Windows can block it, and what to do when the game cannot start."
+++

## What is Fang?

Fang is a small helper included with Darkspinner. It connects the original Darkspore game to Dark Spin and provides the compatibility features needed to play. Darkspinner loads it when you press **PLAY**. It works while the game is running, without replacing the original game files.

You might see two names in a Windows message:

- **fang.dll** is the helper loaded into the game.
- **fangloader.exe** helps the 64-bit launcher start the 32-bit game. A temporary folder in its path is expected.

You do not need to download either file separately. They come with Darkspinner.

## Start here

1. Close the game and Darkspinner.
2. Get the latest Darkspinner from our [Download page](/download/), then open it from your game folder.
3. Open **Windows Security** and look for a recent warning naming **fang.dll**, **fangloader.exe**, or **darkspinner.exe**. Use the matching section below.
4. Try **PLAY** again after addressing the warning.

Keep your saves and Crogenitors. Reinstalling the whole game is not the first step for a Fang loading problem.

## Windows says part of this app has been blocked

Messages such as **“we can't confirm who published fangloader.exe”** or **“An Application Control policy has blocked this file”** mean Windows has stopped a helper from running. A launcher message ending in **“loaderRun: exit status 1”** can also occur when a helper fails; check the Windows notification to find out why.

### Smart App Control

Open **Windows Security > App & browser control > Smart App Control settings**. Smart App Control may block a file when it cannot establish trust in its publisher. This message alone does not establish that the file contains malware.

Microsoft currently provides no exception for a single app in Smart App Control. The preferred option is to use an updated, trusted release or [ask us for help](#still-stuck). If you choose to turn Smart App Control **Off** on your own PC, that reduces protection for other apps too. Read the confirmation on your device before changing it; whether you can turn it back on depends on your Windows version. Then reopen Darkspinner and try again. See [Microsoft's Smart App Control FAQ](https://support.microsoft.com/en-us/windows/security/threat-malware-protection/smart-app-control-frequently-asked-questions).

On a work or school PC, ask the administrator to review the block. Running the launcher as administrator does not grant an exception to an application-control policy.

## Fang is missing or disappears after launch

Darkspinner normally restores its own copy of **fang.dll** automatically. If it remains missing, or disappears again, security software may have quarantined it.

Open **Windows Security > Virus & threat protection > Protection history**, or the quarantine/history page in your antivirus. Check the file name, location, and detection details. Only restore or allow a file after confirming it came from the official Darkspinner download and reviewing the detection. If you are unsure, [contact us](#still-stuck) with the detection name. Microsoft's [Protection history guide](https://support.microsoft.com/en-us/windows/security/windows-security/protection-history-in-the-windows-security-app) explains the available actions.

Restart Darkspinner so it can restore the helper, then try **PLAY**. If Fang is still unavailable, the launcher stops before starting the game and opens this guide. Avoid downloading replacement DLLs from other websites or disabling all antivirus protection.

## Windows shows “Bad Image” for fang.dll

A **Darkspore.exe — Bad Image** window naming **fang.dll**, including reports with **0xc0e90002**, means Windows could not load Fang. It does not necessarily mean your game installation is damaged.

First check for the Windows security warnings described above. If there is no matching block, close Darkspinner, install the latest official release, and retry. If the error continues, send us the complete message and a diagnostic report so we can distinguish a policy block from a damaged or incompatible helper. Do not replace shipped game DLLs or download a standalone Fang DLL.

## Fang could not load, with no Windows warning

The message **“fang.dll failed to load in the game process”** only tells us that loading failed. Check Protection history even if no notification appeared, update Darkspinner, and retry. If those steps do not help, send a report rather than changing unrelated Windows settings.

## Still stuck?

Use **SEND FEEDBACK** in Darkspinner to prepare a diagnostic report. Include your launcher version, Windows version, the full Windows warning or screenshot, and any antivirus detection name. The launcher keeps the detailed technical failure in its logs, even when its on-screen explanation is shorter.

You can also ask in the [Dark Spin Discord](https://discord.gg/pg8uvwtVBS) or [open a GitHub issue](https://github.com/darkspinnet/darkspin/issues/new). Attach diagnostic archives only where you intend to share them.
