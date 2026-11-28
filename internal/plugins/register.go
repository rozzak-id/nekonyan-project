package plugins

import "nekonyan-project/internal/bot"

func RegisterAll(r *bot.Router) {
	bot.RegisterProtectionHooks(r)
	registerMain(r)
	registerInfo(r)
	registerUser(r)
	registerOwner(r)
	registerGroup(r)
	registerSticker(r)
	registerConvert(r)
	registerTools(r)
	registerCek(r)
	registerFun(r)
	registerIslamicPrimbon(r)
	registerRandomAnime(r)
	registerAI(r)
	registerDownload(r)
	registerSearch(r)
	registerStalker(r)
	registerGame(r)
	registerRPG(r)
	registerClan(r)
	registerMenfess(r)
	registerRoleplay(r)
	registerChannelAndJPM(r)
	registerVercel(r)
	registerExtraElysia(r)
}
