const invitationFields = (ids) =>
  ids.map((id) => ({ id, visible: true }));

export const DEFAULT_INVITATION_STRUCTURE = {
  sections: [
    {
      id: "contact",
      visible: true,
      normal: invitationFields(["nickname", "game_id", "messenger", "checkin"]),
      stream: invitationFields(["nickname", "stream_link", "checkin"]),
    },
    {
      id: "settings",
      visible: true,
      normal: invitationFields(["format", "stage", "rounds", "duration", "crossplay"]),
      stream: invitationFields(["region", "connection", "crossplatform", "passcode", "lobby_link"]),
    },
  ],
};

export const INVITATION_SECTION_META = {
  contact: { labelKey: "SectionContactData" },
  settings: { labelKey: "SectionSettings" },
};


export const INVITATION_FIELD_META = {
  nickname: { labelKey: "FieldNickname" },
  game_id: { labelKey: "FieldGameId" },
  messenger: { labelKey: "FieldMessenger" },
  checkin: { labelKey: "FieldCheckIn" },
  format: { labelKey: "FieldFormat" },
  stage: { labelKey: "FieldStage" },
  rounds: { labelKey: "FieldRounds" },
  duration: { labelKey: "FieldDuration" },
  crossplay: { labelKey: "FieldCrossplay" },
  stream_link: { labelKey: "FieldStreamLink" },
  region: { labelKey: "FieldRegion" },
  connection: { labelKey: "FieldConnection" },
  crossplatform: { labelKey: "FieldCrossplatform" },
  passcode: { labelKey: "FieldPasscode" },
  lobby_link: { labelKey: "FieldLobbyLink" },
};

const normalizeFields = (fields, fallback) => {
  const list = Array.isArray(fields) ? fields : [];
  const present = new Set(list.map((f) => f?.id).filter(Boolean));
  const result = list
    .filter((f) => f && typeof f.id === "string")
    .map((f) => ({ id: f.id, visible: f.visible !== false }));

  (fallback || []).forEach((f) => {
    if (!present.has(f.id)) result.push({ id: f.id, visible: true });
  });

  return result;
};

export const normalizeInvitationStructure = (structure) => {
  const source = structure || {};
  const defaultSections = DEFAULT_INVITATION_STRUCTURE.sections;

  const rawSections = Array.isArray(source.sections) ? source.sections : [];
  const sections = rawSections
    .filter((s) => s && typeof s.id === "string")
    .map((s) => {
      const fallback = defaultSections.find((d) => d.id === s.id);
      return {
        id: s.id,
        visible: s.visible !== false,
        normal: normalizeFields(s.normal, fallback?.normal),
        stream: normalizeFields(s.stream, fallback?.stream),
      };
    });

  defaultSections.forEach((s) => {
    if (!sections.some((item) => item.id === s.id)) {
      sections.push(JSON.parse(JSON.stringify(s)));
    }
  });

  return { sections };
};

export const cloneInvitationStructure = (structure) =>
  JSON.parse(JSON.stringify(structure || DEFAULT_INVITATION_STRUCTURE));

export const createDefaultNotificationSystem = () => ({
  urlToTournament: "",
  tournamentSlug: "",
  bracketID: "",
  defaultLocale: "en",
  rules: {
    standardFormat: "FT2",
    finalsFormat: "FT3",
    rounds: 3,
    duration: 60,
    stage: "Any",
  },
  stream: {
    area: "Any",
    language: "EN",
    conn: "Wired",
    crossplatform: false,
    passcode: "0000",
    linkToLobby: "",
  },
  logo: { img: "" },
  game: { name: "tekken" },
  invitationStructure: cloneInvitationStructure(DEFAULT_INVITATION_STRUCTURE),
});
