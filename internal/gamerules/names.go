// Package gamerules 列出两个 level.dat 导出器支持转换的游戏规则。
package gamerules

// Names 依次给出同一规则在 Java 和 Bedrock 存档中使用的字段名。
func Names(yield func(java, bedrock string) bool) {
	for _, rule := range supported {
		if !yield(rule.java, rule.bedrock) {
			return
		}
	}
}

var supported = [...]struct{ java, bedrock string }{
	{"doDaylightCycle", "dodaylightcycle"},
	{"doWeatherCycle", "doweathercycle"},
	{"doFireTick", "dofiretick"},
	{"doInsomnia", "doinsomnia"},
	{"doMobSpawning", "domobspawning"},
	{"doMobLoot", "domobloot"},
	{"doTileDrops", "dotiledrops"},
	{"doEntityDrops", "doentitydrops"},
	{"doLimitedCrafting", "dolimitedcrafting"},
	{"doImmediateRespawn", "doimmediaterespawn"},
	{"keepInventory", "keepinventory"},
	{"mobGriefing", "mobgriefing"},
	{"naturalRegeneration", "naturalregeneration"},
	{"randomTickSpeed", "randomtickspeed"},
	{"playersSleepingPercentage", "playerssleepingpercentage"},
	{"projectilesCanBreakBlocks", "projectilescanbreakblocks"},
	{"pvp", "pvp"},
	{"spawnRadius", "spawnradius"},
	{"commandBlockOutput", "commandblockoutput"},
	{"sendCommandFeedback", "sendcommandfeedback"},
	{"showDeathMessages", "showdeathmessages"},
	{"maxCommandChainLength", "maxcommandchainlength"},
	{"fallDamage", "falldamage"},
	{"fireDamage", "firedamage"},
	{"drowningDamage", "drowningdamage"},
	{"freezeDamage", "freezedamage"},
	{"tntExplosionDropDecay", "tntexplosiondropdecay"},
}
