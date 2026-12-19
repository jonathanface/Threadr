import { useCallback } from "react";

import { api } from "../../../api";
import { useLoader } from "../../../hooks/useLoader";
import { useToaster } from "../../../hooks/useToaster";
import { AlertToastType } from "../../../types/AlertToasts";
import type { SimplifiedAssociation } from "../../../types/Associations";
import { logger } from "../../../utils/logger";

export const useSaveAssociations = (storyId: string | undefined) => {
  const { showLoader, hideLoader } = useLoader();
  const { setAlertState } = useToaster();

  return useCallback(
    async (associationsToSave: SimplifiedAssociation[]) => {
      if (!storyId) return;
      try {
        showLoader();

        const { data } = await api.post(
          `/stories/${storyId}/associations`,
          associationsToSave,
          {
            headers: {
              "Content-Type": "application/json",
            },
          },
        );

        return data;
      } catch (error) {
        logger.error("Error saving associations:", error);
        setAlertState({
          title: "Error saving association",
          message:
            "There was an error saving your association. Please try again later.",
          severity: AlertToastType.error,
          open: true,
        });
      } finally {
        hideLoader();
      }
    },
    [storyId, showLoader, hideLoader, setAlertState],
  );
};
