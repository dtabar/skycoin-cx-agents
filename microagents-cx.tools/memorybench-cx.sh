#!/bin/sh
# memorybench-cx.sh is the cx that memorybench-run.sh hands to codingbench.
# It runs the cx named by MEMORYBENCH_CX on the executor MEMORYBENCH_EXECUTOR
# through "memorybench measure", which logs the peak memory of the run to
# MEMORYBENCH_LOG.
exec "$MEMORYBENCH_TOOL" measure -log "$MEMORYBENCH_LOG" -- "$MEMORYBENCH_CX" "--executor=$MEMORYBENCH_EXECUTOR" "$@"
