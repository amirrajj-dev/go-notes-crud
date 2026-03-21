interface DeleteConfirmationModalProps {
  deleteNoteMutationIsPending: boolean;
  closeDeleteModal: () => void;
  handleDeleteNote: () => void;
}

const DeleteConfirmationModal: React.FC<DeleteConfirmationModalProps> = ({
  closeDeleteModal,
  deleteNoteMutationIsPending,
  handleDeleteNote,
}) => {
  return (
    <div className="fixed inset-0 p-2 z-50 flex items-center justify-center bg-black/50 bg-opacity-50">
      <div className="bg-base-100 p-6 rounded-lg shadow-xl max-w-sm w-full">
        <h3 className="text-lg font-bold text-error mb-4">Confirm Deletion</h3>
        <p className="text-base-content mb-6">
          Are you sure you want to delete this note? This action cannot be
          undone.
        </p>
        <div className="flex justify-end space-x-3">
          <button
            onClick={() => closeDeleteModal()}
            className="btn btn-sm btn-outline btn-base-content"
          >
            Cancel
          </button>
          <button
            onClick={() => handleDeleteNote()}
            disabled={deleteNoteMutationIsPending}
            className="btn btn-sm btn-error text-white disabled:opacity-50"
          >
            {deleteNoteMutationIsPending ? "Deleting..." : "Delete"}
          </button>
        </div>
      </div>
    </div>
  );
};

export default DeleteConfirmationModal;
