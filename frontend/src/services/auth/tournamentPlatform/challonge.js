import { AuthorizeChallonge } from "../../../../wailsjs/go/application/App.js";

export const authorizeChallonge = async ({
  clientID,
  secretClient,
  slotIndex,
}) => {
  return await AuthorizeChallonge(clientID, secretClient, slotIndex);
};
