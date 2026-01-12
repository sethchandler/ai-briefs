# AI Case Brief Generator: A Professor's Guide

Welcome! This tool uses Artificial Intelligence to automatically write detailed legal case briefs for you. You give it a list of cases, and it writes a LaTeX brief for each one.

**You do NOT need to be a programmer to use this.**

## Checklist: Before You Start

Gather these three things before doing anything else.

### 1. An "API Key"
This is a password that allows the tool to talk to the AI.
* **We recommend: [OpenRouter](https://openrouter.ai/)**.
* **Why**: It lets you pick and choose different AI models (like Google's Gemini, Anthropic's Claude, or xAI's Grok) without separate subscriptions. It is "pay as you go" (usually pennies per brief).
* **How to get it**:
    1. Go to [openrouter.ai](https://openrouter.ai/).
    2. Sign up and add a small credit (e.g., $5).
    3. Create a Key.
    4. **Copy it immediately**. It looks like `sk-or-v1-...`. Paste it into a sticky note; you will need it later.

### 2. Your List of Cases (The CSV File)
Create a spreadsheet in Excel with two columns: **Case Name** and **Citation** (or Year).
*   **Row 1 (Header)**: `case_name`, `citation`
*   **Row 2+**: `Marbury v. Madison`, `1803`

**Important**:
*   Save the file as **CSV (Comma Delimited)**.
*   Name it `cases.csv`.
*   Note exactly where you saved it (e.g., your Desktop).

### 3. Determine Your Computer Type
You need to download the correct version of the tool.

*   **Windows**: You almost certainly want the **Windows** version (`windows-amd64`).
*   **Mac**: Click the Apple Logo (top left) -> *About This Mac*.
    *   Does it say "Chip: Apple M1" (or M2, M3)? -> Download **Mac (Apple Silicon)** (`mac-arm64`).
    *   Does it say "Processor: Intel"? -> Download **Mac (Intel)** (`mac-intel`).

---

## Step-by-Step Instructions

### Step 1: Download the Tool
Download the file matching your computer from the links provided to you. Move it to the **same folder** as your `cases.csv` file (e.g., create a folder on your Desktop called `BriefsProject`).

### Step 2: Open the Command Window
This tool runs in a text window, not by clicking an icon.

*   **Windows**:
    1. Open your `BriefsProject` folder.
    2. Hold `Shift` + **Right Click** anywhere in the empty white space of the folder window.
    3. Select **"Open PowerShell window here"** (or "Open in Terminal").

*   **Mac**:
    1. Open your `BriefsProject` folder.
    2. Press `Cmd + Space` to open Spotlight search, type `Terminal`, and hit Enter.
    3. Type `cd ` (type cd followed by a space).
    4. **Drag and drop** the `BriefsProject` folder from Finder into the Terminal window. It will paste the path.
    5. Hit **Enter**.

### Step 3: Run It!
Now you type the command to start the magic. Replace `YOUR_KEY_HERE` with that long `sk-or-v1...` key you saved earlier.

**For Mac Users**:
Type this and hit Enter:
```bash
./ai-briefs-mac-arm64 --file cases.csv --provider openrouter --model "google/gemini-2.0-flash-exp" --api-key "YOUR_KEY_HERE"
```
*(Note: If you have an Intel Mac, replace `arm64` with `intel` in the filename.)*

**For Windows Users**:
Type this and hit Enter:
```powershell
.\ai-briefs-windows-amd64.exe --file cases.csv --provider openrouter --model "google/gemini-2.0-flash-exp" --api-key "YOUR_KEY_HERE"
```

### What Happens Next?
1. The tool will list the cases it is working on.
2. It creates a new folder called `Tex`.
3. Inside, you will find a `.tex` file for every case (e.g., `marbury_v_madison.tex`).
4. You can open these text files or upload them to Overleaf to compile your book.

## Frequently Asked Questions

**"Permission Denied" on Mac?**
Type exactly this and hit Enter: `chmod +x ai-briefs-mac-arm64`
Then try running the command again.

**"Unidentified Developer" Warning?**
Go to System Settings -> Privacy & Security. Scroll down and click "Allow Anyway" for the ai-briefs file.

**Which model should I use?**
In the `--model` part of the command, you can put:
*   `google/gemini-2.0-flash-exp` (Fast, smart, cheap)
*   `openai/gpt-4o` (Very smart, more expensive)
*   `anthropic/claude-3.5-sonnet` (Excellent legal reasoning)
