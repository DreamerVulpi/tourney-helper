import {
  LaunchWidgetElectronicQueue,
  StopWidgetElectronicQueue,
  GetWidgetBaseURL,
} from "../../../wailsjs/go/application/App.js";
import { SERVICE_STATUS } from "../../utils/listStatus.js";
import { useAppStore } from "../../store/useAppStore";

export function useStartToggle(
  isWidgetElectronicQueueRunning,
  setIsWidgetElectronicQueueRunning,
  isProcessing,
  setIsProcessing,
  setStatusWidgetElectronicQueue,
  widgets,
) {
  const toggleStart = async () => {
    if (isProcessing) return;

    setIsProcessing(true);

    if (isWidgetElectronicQueueRunning) {
      try {
        await StopWidgetElectronicQueue();
        setIsWidgetElectronicQueueRunning(false);
        setStatusWidgetElectronicQueue(SERVICE_STATUS.OFF);
      } catch (err) {
        console.error(err);
        setStatusWidgetElectronicQueue(SERVICE_STATUS.ERROR);
      } finally {
        setIsProcessing(false);
      }
      return;
    }

    try {
      setStatusWidgetElectronicQueue(SERVICE_STATUS.STARTING);

      await LaunchWidgetElectronicQueue(widgets);

      const baseUrl = await GetWidgetBaseURL();
      useAppStore.getState().setWidgetBaseUrl(baseUrl || "");

      setIsWidgetElectronicQueueRunning(true);
      setStatusWidgetElectronicQueue(SERVICE_STATUS.RUNNING);
    } catch (err) {
      console.error(err);
      setIsWidgetElectronicQueueRunning(false);
      setStatusWidgetElectronicQueue(SERVICE_STATUS.ERROR);
    } finally {
      setIsProcessing(false);
    }
  };

  return toggleStart;
}
