import type { Note } from "../../../types/note.type";

interface NoteProps {
  note: Note;
  deleteNoteMutationIsPending: boolean;
  goToUpdateMode: (note: Note) => void;
  openDeleteModal: (noteId: string) => void;
}

const NoteItem: React.FC<NoteProps> = ({
  note,
  deleteNoteMutationIsPending,
  goToUpdateMode,
  openDeleteModal,
}) => {
  return (
    <div
      key={note.id}
      className="bg-base-100 rounded-lg shadow-md p-6 flex flex-col justify-between"
    >
      <div>
        <div className="flex justify-between items-center mb-3">
          <h3 className="text-xl font-bold text-success break-all">
            {note.title}
          </h3>
          {note.pinned && <span className="badge badge-success">Pinned</span>}
        </div>
        <p className="text-base-content mb-4 wrap-break-words">
          {note.content}
        </p>
      </div>
      <div className="mt-4 flex justify-end space-x-2">
        <button
          onClick={() =>goToUpdateMode(note)}
          className="btn btn-sm btn-outline btn-info"
        >
          Edit
        </button>
        <button
          onClick={() =>openDeleteModal(note.id)}
          disabled={deleteNoteMutationIsPending}
          className="btn btn-sm btn-error text-white disabled:opacity-50"
        >
          Delete
        </button>
      </div>
    </div>
  );
};

export default NoteItem;
