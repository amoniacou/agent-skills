#!/usr/bin/env python3
import json
import sys

from bash_hook import deny, split_commands, split_words, strip_prefix_words

READ_ONLY = {
    "pr": {"view", "diff", "checks", "list", "status"},
    "issue": {"view", "list", "status"},
}

FIELD_FLAGS = ("-f", "-F", "--field", "--raw-field", "--input")

METHOD_FLAGS = ("-X", "--method")


def flag_value(args, flags):
    for index, arg in enumerate(args):
        for flag in flags:
            if arg == flag:
                return args[index + 1] if index + 1 < len(args) else ""
            if flag.startswith("--") and arg.startswith(flag + "="):
                return arg[len(flag) + 1 :]
            if not flag.startswith("--") and arg.startswith(flag) and len(arg) > len(flag):
                return arg[len(flag) :]
    return None


def has_flag(args, flags):
    return flag_value(args, flags) is not None


def check_api(args):
    method = flag_value(args, METHOD_FLAGS)
    if method is not None:
        if method.upper() == "GET":
            return None
        return "gh api with the method %s changes data on GitHub" % method.upper()
    if "graphql" in args:
        if any("mutation" in arg for arg in args):
            return "gh api graphql with a mutation changes data on GitHub"
        return None
    if has_flag(args, FIELD_FLAGS):
        return "gh api with fields sends a POST request that changes data on GitHub"
    return None


def check_gh(args):
    if not args:
        return None
    group = args[0]
    if group == "api":
        return check_api(args[1:])
    if group not in READ_ONLY:
        return None
    sub = args[1] if len(args) > 1 else ""
    if sub in READ_ONLY[group]:
        return None
    return "gh %s %s publishes or changes data on GitHub" % (group, sub)


def main():
    try:
        payload = json.load(sys.stdin)
    except (json.JSONDecodeError, ValueError):
        sys.exit(0)

    command = (payload.get("tool_input") or {}).get("command") or ""
    if "gh" not in command:
        sys.exit(0)

    for stages in split_commands(command):
        for stage in stages:
            tokens = strip_prefix_words(split_words(stage))
            if not tokens:
                continue
            head = tokens[0]
            if head == "gh" or head.endswith("/gh"):
                reason = check_gh(tokens[1:])
                if reason:
                    deny(
                        "Blocked: %s. Show the full text to the user and agree on it first. "
                        "Then give the command to the user. Only the user runs it, with ! in the prompt." % reason
                    )

    sys.exit(0)


if __name__ == "__main__":
    main()
