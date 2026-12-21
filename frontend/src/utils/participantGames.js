import { listGames } from "./listGames.js";

const DATABASE_GAME_VALUES = {
  "-": "-",
  tekken: "Tekken8",
  sf6: "SF6",
};

export const participantGameOptions = listGames.map((game) => ({
  label: game.label,
  value: DATABASE_GAME_VALUES[game.value] ?? game.value,
}));
