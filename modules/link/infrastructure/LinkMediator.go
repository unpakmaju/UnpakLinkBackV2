package infrastructure

import (
	commoninfra "UnpakSiamida/common/infrastructure"

	create "UnpakSiamida/modules/link/application/CreateLink"
	delete "UnpakSiamida/modules/link/application/DeleteLink"
	getAll "UnpakSiamida/modules/link/application/GetAllLinks"
	get "UnpakSiamida/modules/link/application/GetLink"
	getdefault "UnpakSiamida/modules/link/application/GetLinkDefault"
	setupUuid "UnpakSiamida/modules/link/application/SetupUuidLink"

	givePassword "UnpakSiamida/modules/link/application/GivePassword"
	moveLink "UnpakSiamida/modules/link/application/MoveLink"
	rollbackPassword "UnpakSiamida/modules/link/application/RollbackPassword"
	rollbackTime "UnpakSiamida/modules/link/application/RollbackTime"
	timeLink "UnpakSiamida/modules/link/application/TimeLink"
	update "UnpakSiamida/modules/link/application/UpdateLink"
	domainLink "UnpakSiamida/modules/link/domain"
	eventLink "UnpakSiamida/modules/link/event"

	"github.com/mehdihadeli/go-mediatr"
	"github.com/redis/go-redis/v9"

	// "gorm.io/driver/mysql"
	"gorm.io/gorm"
	// "fmt"
)

func RegisterModuleLink(db *gorm.DB, rdb *redis.Client) error {
	repoLink := NewLinkRepository(db, rdb)

	// Register request handler
	mediatr.RegisterRequestHandler[
		create.CreateLinkCommand,
		string,
	](&create.CreateLinkCommandHandler{
		Repo: repoLink,
	})

	mediatr.RegisterRequestHandler[
		update.UpdateLinkCommand,
		string,
	](&update.UpdateLinkCommandHandler{
		Repo: repoLink,
	})

	mediatr.RegisterRequestHandler[
		moveLink.MoveLinkCommand,
		string,
	](&moveLink.MoveLinkCommandHandler{
		Repo: repoLink,
	})

	mediatr.RegisterRequestHandler[
		givePassword.GivePasswordCommand,
		string,
	](&givePassword.GivePasswordCommandHandler{
		Repo: repoLink,
	})

	mediatr.RegisterRequestHandler[
		timeLink.TimeLinkCommand,
		string,
	](&timeLink.TimeLinkCommandHandler{
		Repo: repoLink,
	})

	mediatr.RegisterRequestHandler[
		rollbackTime.RollbackTimeCommand,
		string,
	](&rollbackTime.RollbackTimeCommandHandler{
		Repo: repoLink,
	})

	mediatr.RegisterRequestHandler[
		rollbackPassword.RollbackPasswordCommand,
		string,
	](&rollbackPassword.RollbackPasswordCommandHandler{
		Repo: repoLink,
	})

	mediatr.RegisterRequestHandler[
		moveLink.MoveLinkCommand,
		string,
	](&moveLink.MoveLinkCommandHandler{
		Repo: repoLink,
	})

	mediatr.RegisterRequestHandler[
		delete.DeleteLinkCommand,
		string,
	](&delete.DeleteLinkCommandHandler{
		Repo: repoLink,
	})

	mediatr.RegisterRequestHandler[
		getdefault.GetLinkDefaultByShortQuery,
		*domainLink.LinkDefault,
	](&getdefault.GetLinkDefaultByShortQueryHandler{
		Repo: repoLink,
	})

	mediatr.RegisterRequestHandler[
		get.GetLinkByUuidQuery,
		*domainLink.Link,
	](&get.GetLinkByUuidQueryHandler{
		Repo: repoLink,
	})

	mediatr.RegisterRequestHandler[
		getAll.GetAllLinksQuery,
		domainLink.PagedLinks,
	](&getAll.GetAllLinksQueryHandler{
		Repo: repoLink,
	})

	mediatr.RegisterRequestHandler[
		setupUuid.SetupUuidLinkCommand,
		string,
	](&setupUuid.SetupUuidLinkCommandHandler{
		Repo: repoLink,
	})

	commoninfra.RegisterDomainEvent(&eventLink.LinkCountEvent{})

	mediatr.RegisterNotificationHandler[eventLink.LinkCountEvent](
		eventLink.NewLinkCountEventHandler(db),
	)

	return nil
}
