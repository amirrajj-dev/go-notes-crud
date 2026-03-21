import { motion } from "framer-motion";

interface CreateNoteSectionProps {
  mode: "create" | "update" | "default";
  mutationMode: boolean;
  newNoteTitle: string;
  newNoteContent: string;
  newNotePinned: boolean;
  setNewNoteTitle: React.Dispatch<React.SetStateAction<string>>;
  setNewNoteContent: React.Dispatch<React.SetStateAction<string>>;
  setNewNotePinned: React.Dispatch<React.SetStateAction<boolean>>;
  setMode : React.Dispatch<React.SetStateAction<"create" | "update" | "default">>;
  resetForm: () => void;
  handleCreateNote: () => void;
  handleUpdateNote : ()=> void;
  createNoteMutationIsPending: boolean;
  updateNoteMutationIsPending: boolean;
}

const CreateNoteSection: React.FC<CreateNoteSectionProps> = ({
  createNoteMutationIsPending,
  handleCreateNote,
  mode,
  mutationMode,
  newNoteContent,
  newNotePinned,
  newNoteTitle,
  handleUpdateNote,
  resetForm,
  setNewNoteContent,
  setNewNotePinned,
  setNewNoteTitle,
  setMode,
  updateNoteMutationIsPending,
}) => {
  return (
    <motion.div
      initial={{ opacity: 0, y: 20 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.5 }}
      className="bg-base-100 rounded-lg shadow-md p-6 mb-8"
    >
      <div className="flex justify-between items-center mb-4">
        <h2 className="text-xl sm:text-2xl font-semibold text-success">
          {mode === "create"
            ? "Create New Note"
            : mode === "update"
              ? "Update Note"
              : "Add a New Note"}
        </h2>
        <button
          onClick={() => {
            if (mutationMode) {
              resetForm();
            } else {
              setMode("create");
            }
          }}
          className={`btn btn-sm sm:btn-md btn-soft btn-success font-bold py-2 px-4 rounded-lg`}
        >
          {mutationMode ? "Cancel" : "New Note"}
        </button>
      </div>

      {mutationMode && (
        <motion.div
          initial={{ opacity: 0, height: 0 }}
          animate={{ opacity: 1, height: "auto" }}
          transition={{ duration: 0.3 }}
          className="space-y-4"
        >
          <input
            type="text"
            placeholder="Note Title"
            value={newNoteTitle}
            onChange={(e) => setNewNoteTitle(e.target.value)}
            className="input outline-none input-success w-full"
          />
          <textarea
            placeholder={"Note Content"}
            value={newNoteContent}
            onChange={(e) => setNewNoteContent(e.target.value)}
            className="textarea textarea-success outline-none w-full min-h-[150px] resize-none"
          ></textarea>
          <div className="flex items-center space-x-2">
            <input
              type="checkbox"
              id="create-pin-checkbox"
              checked={newNotePinned}
              onChange={(e) => setNewNotePinned(e.target.checked)}
              className="checkbox checkbox-success"
            />
            <label htmlFor="create-pin-checkbox" className="text-base-content">
              Pin this note
            </label>
          </div>
          {mode === "create" ? (
            <button
              onClick={handleCreateNote}
              disabled={createNoteMutationIsPending}
              className="btn btn-success btn-soft font-bold py-2 px-4 rounded-lg disabled:opacity-50"
            >
              {createNoteMutationIsPending ? "Saving..." : "Save Note"}
            </button>
          ) : (
            <button
              onClick={handleUpdateNote}
              disabled={updateNoteMutationIsPending}
              className="btn btn-success btn-soft font-bold py-2 px-4 rounded-lg disabled:opacity-50"
            >
              {updateNoteMutationIsPending ? "Updating..." : "Upate Note"}
            </button>
          )}
        </motion.div>
      )}
    </motion.div>
  );
};

export default CreateNoteSection;
