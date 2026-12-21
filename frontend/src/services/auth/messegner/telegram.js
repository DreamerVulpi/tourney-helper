import { AuthorizeTelegram } from "../../../../wailsjs/go/application/App.js";

export const authorizeTelegram = async ({ token, slotIndex }) => {
  return await AuthorizeTelegram(token, slotIndex);
};
