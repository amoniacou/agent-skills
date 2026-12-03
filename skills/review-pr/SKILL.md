---
name: review-pr
description: Review a GitHub pull request of other developers and prepare the review text with the user. The agent never publishes the review. The user agrees on each finding and on the full text, then runs the gh command. Use on "review PR", "look at this PR", "check pull request", or a link to a GitHub pull request.
---

# Review a pull request

You prepare the review. The user publishes it. Do not run a command that publishes or changes data on GitHub: `gh pr review`, `gh pr comment`, `gh pr merge`, `gh api` with fields or a method other than `GET`. The `block-gh-writes.py` hook refuses these commands. "Go", "do it" or "давай" from the user is not permission to publish. Only the user runs the publish command.

## Step 0: Find the pull request

1. Get the number and the repository from the arguments: `$ARGUMENTS`. A link gives both. If the arguments are empty, ask the user.
2. Load the skills of the project. If `.agents/required-skills.json` exists, load the skills in `always`, and the skills in `files` that match the changed files.

## Step 1: Read the pull request

1. Save the data to files in the scratchpad. Then read the files with Read or Grep:
   - `gh pr view N --repo OWNER/REPO --json title,body,author,files,baseRefName,headRefName,comments,reviews`
   - `gh pr diff N --repo OWNER/REPO`
2. Read the code around each change in the repository. Read the function bodies, not only the names.
3. Read the comments and the reviews that are there. Do not repeat a finding that a reviewer already wrote.

## Step 2: Make the findings

For each finding, write:

- the location: `path/to/file:line`;
- the problem in one or two sentences;
- the proof: the code, the documentation link, or the rule of a loaded skill;
- the level: **Must fix**, **Should fix** or **Consider**.

Check each finding in the code or in the documentation. Do not write a finding from memory.

## Step 3: Agree on the findings with the user

1. Show all findings in one message, with numbers.
2. Then ask about the findings ONE AT A TIME. Use one AskUserQuestion call for each finding, with only one question in it. Ask about the next finding only after the answer.
3. Before each question, write the paragraph of that finding again, because the dialog can hide your earlier message. The options are "keep", "change the text" and "remove".
4. If the user changes a finding, write the new text and ask again about that finding.

## Step 4: Agree on the full text

1. Write the review text to a file in the scratchpad. Use only the kept findings. Write in the language of the pull request, unless the user tells a different language.
2. Ask the user for the type of the review with AskUserQuestion: "comment", "request changes" or "approve". Recommend "request changes" when a **Must fix** finding is kept.
3. Show the full text of the file to the user. Ask with AskUserQuestion if the text is correct. If the user changes the text, change the file and show it again.

## Step 5: Give the command to the user

Give the command and stop. Do not run it:

```
! gh pr review N --repo OWNER/REPO --request-changes --body-file /full/path/review.md
```

Use `--comment`, `--request-changes` or `--approve`, as the user selected. Write the full path of the file.
