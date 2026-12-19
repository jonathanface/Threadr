import CloseIcon from "@mui/icons-material/Close";
import { Dialog, IconButton } from "@mui/material";
import { FC } from "react";

import styles from "./portrait-lightbox.module.css";

interface PortraitLightboxProps {
  open: boolean;
  imageURL: string | null;
  alt?: string;
  onClose: () => void;
}

export const PortraitLightbox: FC<PortraitLightboxProps> = ({
  open,
  imageURL,
  alt,
  onClose,
}) => {
  if (!imageURL) return null;
  return (
    <Dialog
      open={open}
      onClose={onClose}
      maxWidth={false}
      slotProps={{
        paper: {
          className: styles.lightboxPaper,
          elevation: 0,
        },
        backdrop: {
          sx: { backgroundColor: "rgba(0, 0, 0, 0.85)" },
        },
      }}
    >
      <div className={styles.lightboxRoot} onClick={onClose}>
        <IconButton
          onClick={(event) => {
            event.stopPropagation();
            onClose();
          }}
          aria-label="Close full-size image"
          className={styles.closeButton}
          size="large"
        >
          <CloseIcon fontSize="large" />
        </IconButton>
        <img
          src={imageURL}
          alt={alt ?? ""}
          className={styles.lightboxImage}
          onClick={(event) => event.stopPropagation()}
        />
      </div>
    </Dialog>
  );
};
