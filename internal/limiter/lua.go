package limiter

const SlidingWindowLua = `
local now_ms = tonumber(ARGV[1])
local window_ms = tonumber(ARGV[2])
local cost = tonumber(ARGV[3])
local dimensions = tonumber(ARGV[4])
local bucket = math.floor(now_ms / window_ms)
local elapsed = now_ms % window_ms
local weight = (window_ms - elapsed) / window_ms
local ttl = window_ms * 2
local min_remaining = 9223372036854775807
local chosen_limit = 0
local blocked_reason = ""

for i = 0, dimensions - 1 do
  local offset = 5 + (i * 3)
  local name = ARGV[offset]
  local key = ARGV[offset + 1]
  local limit = tonumber(ARGV[offset + 2])
  local curr_key = key .. ":" .. bucket
  local prev_key = key .. ":" .. (bucket - 1)
  local curr = tonumber(redis.call("GET", curr_key) or "0")
  local prev = tonumber(redis.call("GET", prev_key) or "0")
  local estimated = math.ceil(curr + (prev * weight))
  local remaining = limit - estimated - cost

  if remaining < min_remaining then
    min_remaining = remaining
    chosen_limit = limit
  end

  if estimated + cost > limit then
    blocked_reason = name
    return {0, blocked_reason, limit, math.max(0, remaining), window_ms - elapsed}
  end
end

for i = 0, dimensions - 1 do
  local offset = 5 + (i * 3)
  local key = ARGV[offset + 1]
  local curr_key = key .. ":" .. bucket
  redis.call("INCRBY", curr_key, cost)
  redis.call("PEXPIRE", curr_key, ttl)
end

return {1, "ok", chosen_limit, math.max(0, min_remaining), 0}
`
