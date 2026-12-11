def mean: if length == 0 then null else add / length end;
def round3: if . == null then null else (. * 1000 | round) / 1000 end;
def stddev: if length < 2 then 0 else (mean as $m | map((. - $m) * (. - $m)) | add / (length - 1) | sqrt) end;
def summary:
  {
    runs: length,
    score: {mean: (map(.score) | mean | round3), stddev: (map(.score) | stddev | round3)},
    turns: (map(.turns) | mean | round3),
    cost_usd: (map(.costUsd) | mean | round3),
    seconds: (map(.durationSeconds) | mean | round3),
    graders: (map(.graders[]) | group_by(.name) | map({key: .[0].name, value: (map(if .passed then 1 else 0 end) | mean | round3)}) | from_entries)
  };

([.cases[] | .name as $name | .arms[][] | select(.error != null) | "\($name): \(.error)"] | unique) as $failed
| if .partial or ($failed | length) > 0 then error("the eval run is not complete: \(if .partial then "partial result" else $failed | join("; ") end)") else . end
| {
  judge_model: .suite.judgeModel,
  cases: (.cases | map({key: .name, value: (.arms | to_entries | map({key: .key, value: (.value | summary)}) | from_entries)}) | from_entries)
}
