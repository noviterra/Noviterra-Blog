-- view Lua 一次原子地"取值并置 0"
-- 使用 DEL 而不是 SET 0 好处是清零后 key 消失 Scan 只会扫到"真正有未同步增量"的文章 天然省掉全量扫描
local v = redis.call('GET', KEYS[1])
if v then
	redis.call('DEL', KEYS[1])
end
return tonumber(v) or 0