import type { ReactNode } from "react";

interface ModalProps {
  isOpen: boolean;
  title?: string;
  onClose: () => void;
  children: ReactNode;
}

export function Modal({ isOpen, title, onClose, children }: ModalProps) {
  if (!isOpen) {
    return null;
  }

  return (
    <div role="dialog" aria-modal="true">
      {title ? <h3>{title}</h3> : null}
      <div>{children}</div>
      <button type="button" onClick={onClose}>
        Close
      </button>
    </div>
  );
}
