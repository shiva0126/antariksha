#!/usr/bin/env bash
# Trains the Astrisk model on this machine's CPU, end to end, and scores it:
#   predict stage (LoRA, continues adapter-sft) -> merge -> GGUF Q8_0 ->
#   llama-server on port 18094 -> llmdata evalpredict on the same sample as
#   the base model (.runtime/llm-data/evalpredict-base.json).
# Usage: scripts/train-local.sh [minutes]   (default 480)
# Further rounds: --setenv=PREDICT_CONTINUE=1 continues from the last predict
# adapter; --setenv=PREDICT_FOCUS=saturn_ingress,match_kuja doubles weak kinds.
# Run it as a resource-limited systemd unit, so it survives the terminal and
# leaves the site and the shell responsive (an unlimited run once pushed the
# load past 80 and stalled WSL):
#   systemd-run --user --unit astrisk-train --working-directory="$PWD" \
#     -p MemoryMax=4G -p MemorySwapMax=1G -p CPUQuota=200% -p Nice=19 -p IOSchedulingClass=idle \
#     scripts/train-local.sh 480
set -euo pipefail
cd "$(dirname "$0")/.."
MINUTES=${1:-480}
SAMPLE=${SAMPLE:-24}
LLM=.runtime/llm
OUT=.runtime/llm-train
log() { echo "$(date +%H:%M:%S) $*" | tee -a "$OUT/train.log"; }

# The local model service is not used by the site; free its memory and CPU.
systemctl --user stop astrisk-llm.service 2>/dev/null || true

# score MODEL NAME: serve a GGUF with fixed settings (no thinking, the chat
# template the model was trained with) and run the prediction sample on it.
score() {
  LD_LIBRARY_PATH=$LLM/llama-b11443 $LLM/llama-b11443/llama-server -m "$1" \
    --host 127.0.0.1 --port 18094 -c 4096 -np 1 -t 2 --jinja --reasoning-budget 0 --alias "$2" >"$OUT/server-$2.log" 2>&1 &
  local srv=$!
  for _ in $(seq 1 120); do curl -sf -m 2 http://127.0.0.1:18094/health >/dev/null && break; sleep 1; done
  bin/llmdata evalpredict -n "$SAMPLE" -base http://127.0.0.1:18094/v1 -model "$2" -out ".runtime/llm-data/evalpredict-$3.json" || true
  kill $srv; wait $srv 2>/dev/null || true
}

if [ ! -s .runtime/llm-data/evalpredict-base.json ]; then
  log "train-local: scoring the base model"
  score "$LLM/Qwen3-0.6B-Q8_0.gguf" qwen3-0.6b base
fi

if [ "${SKIP_TRAIN:-}" != 1 ]; then
log "train-local: predict stage, $MINUTES min"
TRAIN_CHECKPOINTING=1 PYTHONPATH=.runtime/train-deps python3 training/train_cpu.py --stage predict --minutes "$MINUTES" --max-len 1300 --threads 2
PYTHONPATH=.runtime/train-deps python3 training/train_cpu.py --stage merge
fi

log "train-local: converting to GGUF"
PYTHONPATH=.runtime/train-deps:$LLM/convert:$LLM/convert/gguf-py python3 $LLM/convert/convert_hf_to_gguf.py "$OUT/merged" --outfile "$OUT/astrisk-0.6b-f16.gguf" --outtype f16 >/dev/null
LD_LIBRARY_PATH=$LLM/llama-b11443 $LLM/llama-b11443/llama-quantize "$OUT/astrisk-0.6b-f16.gguf" "$LLM/astrisk-0.6b-Q8_0.gguf" Q8_0 >/dev/null
rm -f "$OUT/astrisk-0.6b-f16.gguf"

log "train-local: scoring the trained model"
score "$LLM/astrisk-0.6b-Q8_0.gguf" astrisk-0.6b trained
log "train-local: done"
python3 - <<'PY' | tee -a "$OUT/train.log"
import json
for name in ("base", "trained"):
    try:
        d = json.load(open(f".runtime/llm-data/evalpredict-{name}.json"))["summary"]
        print(f"{name:8} {d['score']}  {d['by_kind']}")
    except FileNotFoundError:
        print(f"{name:8} (not run)")
PY
