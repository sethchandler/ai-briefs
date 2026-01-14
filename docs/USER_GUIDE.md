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

### Step 4: Run It!
Now you type the command to start the magic. Replace `YOUR_KEY_HERE` with that long `sk-or-v1...` key you saved earlier.

**For Mac Users (Apple Silicon)**:
```bash
./ai-briefs-mac-arm64 --file cases.csv --provider openrouter --model "google/gemini-3-flash-preview" --api-key "YOUR_KEY_HERE"
```

**For Windows Users**:
```powershell
.\ai-briefs-windows-amd64.exe --file cases.csv --provider openrouter --model "x-ai/grok-4.1-fast" --api-key "YOUR_KEY_HERE"
```

### What Happens Next?
1. The tool will list the cases it is working on.
2. It creates a new folder called `Tex`.
3. Inside, you will find a `.tex` file for every case (e.g., `marbury_v_madison.tex`).

---

## Customizing the AI (Prompts)

The tool reads its instructions from two text files in the same folder. You can edit these files with any text editor (Notepad, TextEdit, VS Code) to change how the AI writes your briefs. **You do NOT need to redownload or rebuild the tool to change these.**

1.  `system_prompt.txt`: Contains the "rules" for the AI (the 9-section structure, the LaTeX formatting rules, formatting rules, etc.).
2.  `user_prompt.txt`: Contains the template for asking for a specific case (Case Name and Citation).

To customize your briefs, simply open `system_prompt.txt`, change the instructions (e.g., "Add a 10th section on Policy Implications"), save the file, and run the tool again.

## Command Reference

| Flag | Description | Default |
| :--- | :--- | :--- |
| `--file` | **(Required)** Path to your CSV file containing cases. | - |
| `--provider` | AI Service: `gemini`, `openai`, `openrouter`. | `gemini` |
| `--model` | Specific Model ID (e.g., `gpt-4o`, `anthropic/claude-3.5-sonnet`). | `default` |
| `--output` | Folder where `.tex` files will be saved. | `Tex` |
| `--api-key` | Your API Key (if not set via environment variable). | - |
| `--system-prompt`| Path to a custom system instructions file. | `system_prompt.txt` |
| `--user-prompt` | Path to a custom user template file. | `user_prompt.txt` |

### Examples

**Basic Run:**
```bash
./ai-briefs --file cases.csv
```

**Using a Specific Model:**
```bash
./ai-briefs --file cases.csv --provider openrouter --model "anthropic/claude-3.5-sonnet"
```

**Using Custom Prompt Files:**
```bash
./ai-briefs --file cases.csv --system-prompt my_special_rules.txt
```

---

## Turning It Into a Book (Overleaf)

Once the tool finishes, you can turn these text files into a professional PDF book using [Overleaf.com](https://www.overleaf.com/).

### 1. Create a Project
1. Go to Overleaf and click **New Project** -> **Blank Project**.
2. Name it "Constitutional Law Briefs".

### 2. Upload Files
1. In your project, click the **Upload** icon (top left).
2. Drag and drop the **entire `Tex` folder** from your computer into the upload box.
3. Also upload the `template_main.tex` file provided with this tool.

### 3. Generate the File List
You need to tell LaTeX which files to include. We have a helper script for this.
1. In your terminal (where you ran the tool), type:
   ```bash
   ./generate_inputs.sh
   ```
2. It will print a long list like `\input{Tex/marbury_v_madison}`.
3. **Copy** that entire list.

### 4. Build the Book
1. In Overleaf, rename `template_main.tex` to `main.tex`.
2. Open `main.tex`.
3. Paste the list you copied into the section marked `% --- YOUR CASE BRIEFS GO HERE ---`.
4. Click **Recompile**.
5. You now have a PDF book!

## Frequently Asked Questions

**"Permission Denied" on Mac?**
Type exactly this and hit Enter: `chmod +x ai-briefs-mac-arm64`
Then try running the command again.

**"Unidentified Developer" Warning?**
Go to System Settings -> Privacy & Security. Scroll down and click "Allow Anyway" for the ai-briefs file.

**Which model should I use?**
We recommend using **OpenRouter** to access the latest 2026-era models:
*   `google/gemini-3-flash-preview` (Extremely fast, huge context window)
*   `x-ai/grok-4.1-fast` (Excellent reasoning, unfiltered perspective)
*   `openai/gpt-5` (State of the art reasoning)
*   `anthropic/claude-3.7-opus` (Top-tier legal analysis)
