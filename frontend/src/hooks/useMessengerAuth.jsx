import { useCallback } from "react";
import { AuthorizeMessenger } from "../services/auth/messegner/index.js";
import { AUTH_STATUS } from "../utils/authStatus";
import { useSlotStatus } from "./App/useSlotsStatus.js";

export const useMessengerAuth = ({
  locale,
  activeDeliveryMethod,
  setActiveDeliveryMethod,
  setAuthFlags,
  setValidationAlert,
  authorizations,
  updateConfig,
  updatePlatformSlot,
  debouncedSaveAuthorizations, // ← добавь, если ещё не передан
}) => {
  const { markSlotStatus } = useSlotStatus({
    authorizations,
    updateConfig,
    updatePlatformSlot,
  });

  const handleMessengerClick = useCallback(
    (messengerName) => {
      const next =
        activeDeliveryMethod === messengerName ? "" : messengerName;
      setActiveDeliveryMethod(next);
    },
    [activeDeliveryMethod, setActiveDeliveryMethod]
  );

  const authorizeMessengerSlot = useCallback(
    async (messengerName, slotIndex) => {
      const platform = authorizations?.[messengerName];
      const slot = platform?.slots?.[slotIndex];

      if (!slot) {
        setValidationAlert({
          isOpen: true,
          message: locale.Platform.RequireMsgMessengerPlatform,
        });
        return;
      }

      const { token, clientID, secretClient, guildID } = slot;
      const isTelegram = messengerName === "telegram";

      const missingFields = isTelegram
        ? !token
        : !token || !clientID || !secretClient || !guildID;

      if (missingFields) {
        setValidationAlert({
          isOpen: true,
          message: locale.Platform.RequireMsgMessengerPlatform,
        });
        return;
      }

      const normalizeToken = (platformName, value) => {
        const trimmed = String(value || "").trim();
        return platformName === "discord"
          ? trimmed.replace(/^bot\s+/i, "").trim()
          : trimmed;
      };

      const normalizedToken = normalizeToken(messengerName, token);
      const duplicateToken = ["discord", "telegram"].some((platformName) =>
        (authorizations?.[platformName]?.slots || []).some((other, index) => {
          if (platformName === messengerName && index === slotIndex) return false;
          return normalizeToken(platformName, other?.token) === normalizedToken;
        }),
      );

      if (duplicateToken) {
        setValidationAlert({
          isOpen: true,
          message: locale.Platform.DuplicateBotToken,
        });
        return;
      }

      debouncedSaveAuthorizations?.flush?.();

      await markSlotStatus(messengerName, slotIndex, AUTH_STATUS.PENDING, "");

      try {
        await AuthorizeMessenger(messengerName, {
          token,
          clientID,
          secretClient,
          slotIndex,
        });

      } catch (err) {
        console.error(err);

        const reason = err?.message || String(err);
        const duplicate = reason.toLowerCase().includes("delivery duplicate token");
        await markSlotStatus(
          messengerName,
          slotIndex,
          AUTH_STATUS.UNAUTHORIZED,
          reason
        );

        setValidationAlert({
          isOpen: true,
          message: duplicate ? locale.Platform.DuplicateBotToken : reason,
        });
        if (!duplicate) {
          setAuthFlags((prev) => ({ ...prev, [messengerName]: false }));
        }
      }
    },
    [
      authorizations,
      locale,
      markSlotStatus,
      setAuthFlags,
      setValidationAlert,
      debouncedSaveAuthorizations,
    ]
  );

  return { handleMessengerClick, authorizeMessengerSlot };
};