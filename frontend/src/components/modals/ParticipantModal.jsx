import React, { useState, useEffect } from "react";
import { Field } from "../ui/Field.jsx";
import { ToggleSwitch } from "../ui/ToggleSwitch.jsx";
import { Modal } from "../modals/Modal.jsx";
import { ValidationModal } from "../ValidationModal.jsx";
import { GetParticipantAccounts, Log } from "../../../wailsjs/go/application/App.js";
import { participantGameOptions } from "../../utils/participantGames.js";
import {
  X,
  Plus,
  UserPlus,
  Save,
  Hash,
  RefreshCcw,
  Edit3,
  User,
  UserKey,
  Locate,
  Languages,
  UserStar,
  MessageCircle,
  Gamepad2,
  Trophy,
  Users,
  Ban,
  Mail,
  Phone,
} from "lucide-react";

const MESSENGER_PLATFORMS = new Set(["discord", "telegram"]);
const TOURNAMENT_PLATFORMS = new Set(["startgg", "challonge"]);

const normalizeContactPlatform = (value) =>
  String(value ?? "").trim().toLowerCase();

const ParticipantModal = ({
  isOpen,
  onClose,
  onConfirm,
  onSave,
  participantData = null,
  teams = [],
  locale,
  activeFilter,
  themeClasses,
  loading = false,
}) => {
  const isEditMode = Boolean(participantData);
  const isEditingBannedPlayer =
    isEditMode &&
    (participantData.isBanned === "banned" ||
      participantData.status === "banned");
  const isBanMode = activeFilter === "banned" && !isEditMode;
  const showBanFields = isBanMode || isEditingBannedPlayer;

  const modalConfig = {
    create: {
      title: locale.Label,
      icon: UserPlus,
      color: "blue",
    },

    edit: {
      title: locale.EditTitle,
      icon: Edit3,
      color: "amber",
    },

    ban: {
      title: locale.AddBanTitle,
      icon: Ban,
      color: "red",
    },

    editBan: {
      title: locale.EditBanTitle,
      icon: Ban,
      color: "red",
    },
  };

  const modalMode = isBanMode
    ? "ban"
    : isEditingBannedPlayer
      ? "editBan"
      : isEditMode
        ? "edit"
        : "create";
  const cfg = modalConfig[modalMode];

  const [formData, setFormData] = useState({
    nickname: "",
    gameName: "-",
    gameId: "",
    email: "",
    phone: "",
    region: "Europe",
    locale: "EN",
    rating: 0,
    teamId: "",
    messengers: [],
    tournaments: [],
  });

  const [banData, setBanData] = useState({
    typeBan: "software/cheats",
    reason: "",
    duration: 30,
    unit: "days",
    isPermanent: false,
  });

  const [validationAlert, setValidationAlert] = useState({
    isOpen: false,
    message: "",
  });

  const banReasons = [
    {
      value: "software/cheats",
      label: locale.AddBanFields.ListViolationCategories.UsingSoftwareOrCheats,
    },
    {
      value: "toxic/insults",
      label: locale.AddBanFields.ListViolationCategories.ToxicBehavior,
    },
    {
      value: "rules/violation",
      label: locale.AddBanFields.ListViolationCategories.ViolationOfRules,
    },
    {
      value: "match/sabotage",
      label: locale.AddBanFields.ListViolationCategories.SabotageMatches,
    },
    {
      value: "smurfing",
      label: locale.AddBanFields.ListViolationCategories.Smurfing,
    },
  ];

  const requiredFields = [
    {
      value: formData.nickname,
      message: locale.AddModalWindow.RequireMsgNickname,
    },
    {
      value: formData.gameId,
      message: locale.AddModalWindow.RequireMsgGameID,
    },
  ];

  useEffect(() => {
    if (isOpen) {
      if (participantData) {
        setFormData({
          nickname:
            participantData.gameNickname || participantData.nickname || "",
          gameName: participantData.gameName || "-",
          gameId: participantData.gameId || participantData.game_id || "",
          email:
            participantData.email ||
            participantData.contactData ||
            participantData.contact_data ||
            "",
          phone: participantData.phone || "",
          region: participantData.region || "Europe",
          locale: participantData.locale || "EN",
          rating: participantData.rating || 0,
          teamId:
            participantData.teamId ??
            participantData.teamID ??
            participantData.team_id ??
            "",
          messengers: participantData.messengerLogin
            ? [
                {
                  platform: participantData.messengerName || "Discord",
                  login: participantData.messengerLogin,
                  platformId: participantData.messengerId || "",
                },
              ]
            : [],
          tournaments: participantData.tournamentPlatformLogin
            ? [
                {
                  platform:
                    participantData.tournamentPlatformName || "Startgg",
                  login: participantData.tournamentPlatformLogin,
                  platformId: participantData.tournamentPlatformId || "",
                },
              ]
            : [],
        });

        const isPlayerBanned =
          participantData.isBanned === "banned" ||
          participantData.status === "banned";
        if (isPlayerBanned) {
          setBanData({
            typeBan:
              participantData.type_ban ||
              participantData.typeBan ||
              "software/cheats",
            reason: participantData.reason || "",
            duration: participantData.duration || 30,
            unit: participantData.unit || "days",
            isPermanent:
              participantData.isPermanent ||
              participantData.expiresAt === null ||
              false,
          });
        }
      } else {
        setFormData({
          nickname: "",
          gameName: "-",
          gameId: "",
          email: "",
          phone: "",
          region: "Europe",
          locale: "EN",
          rating: 0,
          teamId: "",
          messengers: [],
          tournaments: [],
        });
        setBanData({
          typeBan: "software/cheats",
          reason: "",
          duration: 30,
          unit: "days",
          isPermanent: false,
        });
      }
    }
  }, [participantData, isOpen]);

  useEffect(() => {
    if (!isOpen || !participantData?.id) return;

    let cancelled = false;

    GetParticipantAccounts(participantData.id)
      .then((accounts) => {
        if (cancelled || !Array.isArray(accounts)) return;

        const messengers = accounts
          .filter((account) =>
            MESSENGER_PLATFORMS.has(normalizeContactPlatform(account.platform_name)),
          )
          .map((account) => ({
            platform: account.platform_name,
            login: account.platform_login || "",
            platformId: account.platform_id || "",
          }));

        const tournaments = accounts
          .filter((account) =>
            TOURNAMENT_PLATFORMS.has(
              normalizeContactPlatform(account.platform_name),
            ),
          )
          .map((account) => ({
            platform: account.platform_name,
            login: account.platform_login || "",
            platformId: account.platform_id || "",
          }));

        const emailAccount = accounts.find(
          (account) => normalizeContactPlatform(account.platform_name) === "email",
        );
        const phoneAccount = accounts.find(
          (account) => normalizeContactPlatform(account.platform_name) === "phone",
        );

        setFormData((prev) => ({
          ...prev,
          messengers,
          tournaments,
          email: emailAccount?.contact_data ?? prev.email,
          phone: phoneAccount?.contact_data ?? prev.phone,
        }));
      })
      .catch((err) => {
        console.error("[ParticipantModal] failed to load accounts:", err);
      });

    return () => {
      cancelled = true;
    };
  }, [isOpen, participantData?.id]);

  if (!isOpen) return null;

  const handleSave = () => {
    const trimmedNickname = formData.nickname.trim();
    const trimmedGameId = formData.gameId.trim();

    const invalidField = requiredFields.find((field) => !field.value.trim());

    if (invalidField) {
      setValidationAlert({
        isOpen: true,
        message: invalidField.message,
      });
      return;
    }

    if (formData.messengers.some((contact) => !contact.login.trim())) {
      setValidationAlert({
        isOpen: true,
        message: locale.AddModalWindow.ErrActivateMessengerNoLogin,
      });
      return;
    }

    if (formData.tournaments.some((contact) => !contact.login.trim())) {
      setValidationAlert({
        isOpen: true,
        message: locale.AddModalWindow.ErrActivateTourneyNoLogin,
      });
      return;
    }

    const isAlreadyBanned =
      participantData &&
      (participantData.isBanned === "banned" ||
        participantData.status === "banned");
    const basePayload = {
      ...formData,
      id: participantData?.id || null,
      nickname: trimmedNickname,
      gameId: trimmedGameId,
      email: formData.email.trim(),
      phone: formData.phone.trim(),
      contacts: [
        ...formData.messengers.map((contact) => ({
          platform: contact.platform,
          login: contact.login.trim(),
          platformId: contact.platformId || "",
        })),
        ...formData.tournaments.map((contact) => ({
          platform: contact.platform,
          login: contact.login.trim(),
          platformId: contact.platformId || "",
        })),
      ],
    };

    if (isBanMode || isAlreadyBanned) {
      onSave({
        ...basePayload,
        isDirectBan: isBanMode,
        banInfo: {
          ...banData,
          reason: banData.reason || "No reason",
          duration: banData.isPermanent ? 0 : Number(banData.duration),
        },
      });
    } else {
      onSave(basePayload);
    }
  };

  const footer = (
    <button
      onClick={handleSave}
      disabled={loading}
      className={`
        w-full
        flex
        items-center
        justify-center
        gap-3
        h-[56px]
        rounded-xl
        font-black
        uppercase
        italic
        tracking-wider
        
        text-white

        ${
          isBanMode || isEditingBannedPlayer
            ? "bg-red-600 hover:bg-red-500 shadow-lg shadow-red-600/10"
            : isEditMode
              ? "bg-amber-600 hover:bg-amber-500"
              : "bg-blue-600 hover:bg-blue-500"
        }

        ${loading ? "opacity-50 cursor-not-allowed" : ""}
        `}
    >
      <Save size={18} />

      {loading
        ? locale.AddModalWindow.ProcessingButtonLabel
        : isBanMode
          ? locale.AddModalWindow.BanAndSaveButtonLabel
          : isEditingBannedPlayer
            ? locale.AddModalWindow.EditBanNoteButtonLabel
            : isEditMode
              ? locale.AddModalWindow.SaveChangesButtonLabel
              : locale.AddModalWindow.CreateNoteButtonLabel}
    </button>
  );

  const labelClasses = `text-[9px] font-black uppercase italic px-1 ${themeClasses.label}'
    }`;

  return (
    <>
      <Modal
        isOpen={isOpen}
        onClose={onClose}
        loading={loading}
        title={
          isBanMode
            ? locale.AddBanTitle
            : isEditingBannedPlayer
              ? locale.EditBanTitle
              : isEditMode
                ? locale.EditTitle
                : locale.Label
        }
        icon={
          isBanMode || isEditingBannedPlayer
            ? Ban
            : isEditMode
              ? Edit3
              : UserPlus
        }
        iconColor={
          isBanMode || isEditingBannedPlayer
            ? "red"
            : isEditMode
              ? "amber"
              : "blue"
        }
        variant={isBanMode || isEditingBannedPlayer ? "banned" : "default"}
        themeClasses={themeClasses}
        scrollBarClass={
          isBanMode || isEditingBannedPlayer
            ? "custom-scrollbar-red"
            : isEditMode
              ? "custom-scrollbar-orange"
              : ""
        }
        footer={footer}
      >
        <div className="p-6 max-h-[70vh] overflow-y-auto space-y-6">
          <div className="grid grid-cols-2 gap-2">
            <div className="col-span-2 sm:col-span-1">
              <Field
                label={locale.AddModalWindow.Nickname}
                icon={User}
                placeholder="Player1"
                value={formData.nickname}
                onChange={(value) =>
                  setFormData({ ...formData, nickname: value })
                }
                themeClasses={themeClasses}
              />
            </div>

            <div className="col-span-2 sm:col-span-1">
              <Field
                label={locale.AddModalWindow.GameID}
                icon={UserKey}
                placeholder="XXXX-XXXX-XXXX"
                value={formData.gameId}
                onChange={(value) =>
                  setFormData({ ...formData, gameId: value })
                }
                themeClasses={themeClasses}
              />
            </div>

            <div className="col-span-2 sm:col-span-1">
              <Field
                label={locale.AddModalWindow.Email}
                icon={Mail}
                placeholder="player@example.com"
                value={formData.email}
                onChange={(value) =>
                  setFormData({ ...formData, email: value })
                }
                themeClasses={themeClasses}
              />
            </div>

            <div className="col-span-2 sm:col-span-1">
              <Field
                label={locale.AddModalWindow.Phone}
                icon={Phone}
                placeholder="+7 999 123-45-67"
                value={formData.phone}
                onChange={(value) =>
                  setFormData({ ...formData, phone: value })
                }
                themeClasses={themeClasses}
              />
            </div>

            <div className="col-span-2 sm:col-span-1">
              <Field
                label={locale.AddModalWindow.Region}
                icon={Locate}
                variant="select"
                value={formData.region}
                onChange={(value) =>
                  setFormData({ ...formData, region: value })
                }
                items={[
                  {
                    label: locale.AddModalWindow.ListRegions.Europe,
                    value: "Europe",
                  },
                  {
                    label: locale.AddModalWindow.ListRegions.Asia,
                    value: "Asia",
                  },
                  {
                    label: locale.AddModalWindow.ListRegions.Africa,
                    value: "Africa",
                  },
                  {
                    label: locale.AddModalWindow.ListRegions.NorthAmerica,
                    value: "NorthAmerica",
                  },
                  {
                    label: locale.AddModalWindow.ListRegions.SouthAmerica,
                    value: "SouthAmerica",
                  },
                  {
                    label: locale.AddModalWindow.ListRegions.Other,
                    value: "Other",
                  },
                ]}
                themeClasses={themeClasses}
              />
            </div>

            <div className="col-span-2 sm:col-span-1">
              <Field
                label={locale.AddModalWindow.Language}
                icon={Languages}
                variant="select"
                value={formData.locale}
                onChange={(value) =>
                  setFormData({ ...formData, locale: value })
                }
                items={[
                  {
                    label: "EN",
                    value: "EN",
                  },
                  {
                    label: "RU",
                    value: "RU",
                  },
                ]}
                themeClasses={themeClasses}
              />
            </div>
            <div className="col-span-2">
              <Field
                label={locale.AddModalWindow.GameLabel}
                icon={Gamepad2}
                variant="select"
                value={formData.gameName}
                onChange={(value) =>
                  setFormData({ ...formData, gameName: value })
                }
                items={
                  participantGameOptions.some(
                    (option) => option.value === formData.gameName,
                  )
                    ? participantGameOptions
                    : [
                        {
                          label: formData.gameName || "-",
                          value: formData.gameName || "-",
                        },
                        ...participantGameOptions,
                      ]
                }
                themeClasses={themeClasses}
              />
            </div>
            <div className="col-span-2 sm:col-span-1">
              <Field
                label={locale.AddModalWindow.Rating}
                icon={UserStar}
                isNumber={true}
                placeholder="100"
                value={formData.rating}
                onChange={(value) =>
                  setFormData({ ...formData, rating: parseInt(value) || 0 })
                }
                themeClasses={themeClasses}
              />
            </div>
            <div className="col-span-2 sm:col-span-1">
              <Field
                label={locale.AddModalWindow.TeamLabel}
                icon={Users}
                variant="multiselect"
                single
                searchable
                value={formData.teamId ? [String(formData.teamId)] : []}
                onChange={(values) =>
                  setFormData({
                    ...formData,
                    teamId: values?.[0] ?? "",
                  })
                }
                items={teams.map((team) => ({
                  value: String(team.id),
                  label: team.tag
                    ? `[${team.tag}] ${team.name}`
                    : team.name,
                }))}
                locale={locale.AddModalWindow}
                placeholder={locale.AddModalWindow.TeamLabel}
                height="2.1rem"
                themeClasses={themeClasses}
              />
            </div>
          </div>

          <div className="space-y-4">
            <div className="space-y-2">
              {formData.messengers.length > 0 && (
                <label className={labelClasses}>
                  {locale.AddModalWindow.ContactOfMessengerLabel}
                </label>
              )}

              {formData.messengers.map((contact, index) => (
                <div
                  key={`messenger-${index}`}
                  className={`grid grid-cols-[1fr_1fr_auto] gap-2 rounded-xl border p-3 ${themeClasses.divider}`}
                >
                  <Field
                    variant="select"
                    icon={MessageCircle}
                    value={contact.platform}
                    onChange={(value) =>
                      setFormData((prev) => ({
                        ...prev,
                        messengers: prev.messengers.map((item, itemIndex) =>
                          itemIndex === index
                            ? { ...item, platform: value, platformId: "" }
                            : item,
                        ),
                      }))
                    }
                    items={[
                      { label: "Discord", value: "Discord" },
                      { label: "Telegram", value: "Telegram" },
                    ].filter(
                      (option) =>
                        option.value === contact.platform ||
                        !formData.messengers.some(
                          (item) => item.platform === option.value,
                        ),
                    )}
                    themeClasses={themeClasses}
                  />
                  <Field
                    placeholder="Login"
                    icon={User}
                    value={contact.login}
                    onChange={(value) =>
                      setFormData((prev) => ({
                        ...prev,
                        messengers: prev.messengers.map((item, itemIndex) =>
                          itemIndex === index
                            ? { ...item, login: value }
                            : item,
                        ),
                      }))
                    }
                    themeClasses={themeClasses}
                  />
                  <button
                    type="button"
                    onClick={() =>
                      setFormData((prev) => ({
                        ...prev,
                        messengers: prev.messengers.filter(
                          (_, itemIndex) => itemIndex !== index,
                        ),
                      }))
                    }
                    className="flex h-[2.4rem] w-9 items-center justify-center self-end rounded-lg text-slate-500 transition-colors hover:text-red-500"
                    aria-label="Remove messenger contact"
                  >
                    <X size={14} />
                  </button>
                </div>
              ))}

              {formData.messengers.length < 2 && (
                <Field
                  labelButton={locale.AddModalWindow.AddContactOfMessenger}
                  icon={Plus}
                  variant="button"
                  onClick={() => {
                    const used = new Set(
                      formData.messengers.map((item) => item.platform),
                    );
                    const next = ["Discord", "Telegram"].find(
                      (platform) => !used.has(platform),
                    );
                    if (!next) return;
                    setFormData((prev) => ({
                      ...prev,
                      messengers: [
                        ...prev.messengers,
                        { platform: next, login: "", platformId: "" },
                      ],
                    }));
                  }}
                  themeClasses={themeClasses}
                />
              )}
            </div>

            <div className="space-y-2">
              {formData.tournaments.length > 0 && (
                <label className={labelClasses}>
                  {locale.AddModalWindow.DataOfTourneyPlatformLabel}
                </label>
              )}

              {formData.tournaments.map((contact, index) => (
                <div
                  key={`tournament-${index}`}
                  className={`grid grid-cols-[1fr_1fr_auto] gap-2 rounded-xl border p-3 ${themeClasses.divider}`}
                >
                  <Field
                    variant="select"
                    icon={Trophy}
                    value={contact.platform}
                    onChange={(value) =>
                      setFormData((prev) => ({
                        ...prev,
                        tournaments: prev.tournaments.map((item, itemIndex) =>
                          itemIndex === index
                            ? { ...item, platform: value, platformId: "" }
                            : item,
                        ),
                      }))
                    }
                    items={[
                      { label: "Start.gg", value: "Startgg" },
                      { label: "Challonge", value: "Challonge" },
                    ].filter(
                      (option) =>
                        option.value === contact.platform ||
                        !formData.tournaments.some(
                          (item) => item.platform === option.value,
                        ),
                    )}
                    themeClasses={themeClasses}
                  />
                  <Field
                    placeholder="Login"
                    icon={User}
                    value={contact.login}
                    onChange={(value) =>
                      setFormData((prev) => ({
                        ...prev,
                        tournaments: prev.tournaments.map((item, itemIndex) =>
                          itemIndex === index
                            ? { ...item, login: value }
                            : item,
                        ),
                      }))
                    }
                    themeClasses={themeClasses}
                  />
                  <button
                    type="button"
                    onClick={() =>
                      setFormData((prev) => ({
                        ...prev,
                        tournaments: prev.tournaments.filter(
                          (_, itemIndex) => itemIndex !== index,
                        ),
                      }))
                    }
                    className="flex h-[2.4rem] w-9 items-center justify-center self-end rounded-lg text-slate-500 transition-colors hover:text-red-500"
                    aria-label="Remove tournament contact"
                  >
                    <X size={14} />
                  </button>
                </div>
              ))}

              {formData.tournaments.length < 2 && (
                <Field
                  labelButton={locale.AddModalWindow.AddDataOfTourneyPlatform}
                  icon={Plus}
                  variant="button"
                  onClick={() => {
                    const used = new Set(
                      formData.tournaments.map((item) => item.platform),
                    );
                    const next = ["Startgg", "Challonge"].find(
                      (platform) => !used.has(platform),
                    );
                    if (!next) return;
                    setFormData((prev) => ({
                      ...prev,
                      tournaments: [
                        ...prev.tournaments,
                        { platform: next, login: "", platformId: "" },
                      ],
                    }));
                  }}
                  themeClasses={themeClasses}
                />
              )}
            </div>
          </div>

          {showBanFields && (
            <div
              className={`p-4 rounded-xl border relative ${themeClasses.divider}`}
            >
              <div className="grid grid-cols-2 gap-2">
                <div className="col-span-2 sm:col-span-1">
                  <Field
                    variant="select"
                    label={locale.AddBanFields.ViolationCategoryLabel}
                    value={banData.typeBan}
                    onChange={(value) =>
                      setBanData({ ...banData, typeBan: value })
                    }
                    themeClasses={themeClasses}
                    items={banReasons}
                  />
                </div>
                <div className="col-span-2 sm:col-span-1 flex items-center h-[46px] sm:mt-6">
                  <ToggleSwitch
                    label={locale.AddBanFields.PermanentBanLabel}
                    icon={Ban}
                    checked={banData.isPermanent}
                    color="red"
                    themeClasses={themeClasses}
                    onChange={(value) =>
                      setBanData({ ...banData, isPermanent: value })
                    }
                  />
                </div>

                {!banData.isPermanent && (
                  <>
                    <div className="col-span-2 sm:col-span-1">
                      <Field
                        label={locale.AddBanFields.ValidityPeriodLabel}
                        value={banData.duration}
                        isNumber={true}
                        onChange={(value) =>
                          setBanData({
                            ...banData,
                            duration: parseInt(value) || 1,
                          })
                        }
                        themeClasses={themeClasses}
                      />
                    </div>
                    <div className="col-span-2 sm:col-span-1">
                      <Field
                        label={locale.AddBanFields.UnitOfMeasurementLabel}
                        value={banData.unit}
                        variant="select"
                        onChange={(value) =>
                          setBanData({ ...banData, unit: value })
                        }
                        themeClasses={themeClasses}
                        items={[
                          {
                            label:
                              locale.AddBanFields.ListUnitsOfMeasurement.Days,
                            value: "days",
                          },
                          {
                            label:
                              locale.AddBanFields.ListUnitsOfMeasurement.Months,
                            value: "months",
                          },
                        ]}
                      />
                    </div>
                  </>
                )}

                <div className="col-span-2">
                  <Field
                    label={locale.AddBanFields.DescriptionViolationLabel}
                    variant="textarea"
                    placeholder={locale.AddBanFields.DescriptionTip}
                    value={banData.reason}
                    onChange={(value) =>
                      setBanData({ ...banData, reason: value })
                    }
                    themeClasses={themeClasses}
                  />
                </div>
              </div>
            </div>
          )}
        </div>
      </Modal>
      <ValidationModal
        isOpen={validationAlert.isOpen}
        onClose={() =>
          setValidationAlert({
            isOpen: false,
            message: "",
          })
        }
        message={validationAlert.message}
        themeClasses={themeClasses}
        locale={locale}
      />
    </>
  );
};

export default ParticipantModal;
