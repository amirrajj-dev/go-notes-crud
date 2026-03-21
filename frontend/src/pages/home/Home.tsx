import { useGetMe } from "../../hooks/queries/user";
import { useNotes } from "../../hooks/queries/notes";
import { useUpdateNote } from "../../hooks/mutations/update-note";
import { useCreateNote } from "../../hooks/mutations/create-note";
import { useDeleteNote } from "../../hooks/mutations/delete-note";
import { useState } from "react";
import { motion } from "framer-motion";
import { toast } from "sonner";
import type { Note, UpdateNoteRequest } from "../../types/note.type";
import NoteItem from "./ui/NoteItem";
import DeleteConfirmationModal from "./ui/DeleteConfirmationModal";
import CreateNoteSection from "./ui/CreateNoteSection";

const Home = () => {
  const { isLoading: isUserLoading } = useGetMe();
  const {
    data: notesData,
    isLoading: isNotesLoading,
    isError: isNotesError,
    error: notesError,
  } = useNotes();
  const createNoteMutation = useCreateNote();
  const deleteNoteMutation = useDeleteNote();
  const updateNoteMutation = useUpdateNote("");
  const [mode, setMode] = useState<"create" | "update" | "default">("default");
  const [noteToUpdateId, setNoteToUpdateId] = useState<string | null>(null);
  const [noteToDeleteId, setNoteToDeleteId] = useState<string | null>(null);
  const [newNoteTitle, setNewNoteTitle] = useState("");
  const [newNoteContent, setNewNoteContent] = useState("");
  const [newNotePinned, setNewNotePinned] = useState<boolean>(false);
  const [isDeleteModalOpen, setIsDeleteModalOpen] = useState<boolean>(false);
  const [searchTxt, setSearchTxt] = useState("");

  const notes = notesData?.data?.filter((note) => note && note.id) || [];
  const allNotes = notes || [];
  const filteredNotes = allNotes.filter(
    (note) =>
      note.title.toLowerCase().includes(searchTxt.toLowerCase()) ||
      note.content.toLowerCase().includes(searchTxt.toLowerCase()),
  );

  const validate = () => {
    if (!newNoteTitle.trim() || !newNoteContent.trim()) {
      toast.info("Please enter a title and content for your note.");
      return;
    }
    if (newNoteTitle.length < 2) {
      toast.info("Title must Be at Least 2 Characters Long");
      return;
    }
  };

  const resetForm = () => {
    setNewNoteTitle("");
    setNewNoteContent("");
    setNewNotePinned(false);
    setMode("default");
    setNoteToUpdateId(null);
  };

  const handleCreateNote = () => {
    validate();
    createNoteMutation.mutate({
      title: newNoteTitle,
      content: newNoteContent,
      pinned: newNotePinned,
    });
    resetForm();
  };

  const handleDeleteNote = () => {
    console.log(noteToDeleteId);
    if (noteToDeleteId) {
      deleteNoteMutation.mutate(noteToDeleteId);
    }
    setIsDeleteModalOpen(false);
    setNoteToDeleteId(null);
  };

  const handleUpdateNote = () => {
    validate();
    const updates: UpdateNoteRequest = {};
    updates.pinned = newNotePinned;
    if (newNoteTitle) {
      updates.title = newNoteTitle;
    }
    if (newNoteContent) {
      updates.content = newNoteContent;
    }
    updateNoteMutation.mutate({
      noteId: noteToUpdateId as string,
      data: updates,
    });
    resetForm();
  };

  const mutationMode = mode === "create" || mode === "update";

  const goToUpdateMode = (note: Note) => {
    setNoteToUpdateId(note.id);
    setNewNoteTitle(note.title);
    setNewNoteContent(note.content);
    setNewNotePinned(note.pinned);
    setMode("update");
  };

  const openDeleteModal = (noteId: string) => {
    setNoteToDeleteId(noteId);
    setIsDeleteModalOpen(true);
  };

  const closeDeleteModal = () => {
    setIsDeleteModalOpen(false);
    setNoteToDeleteId(null);
  };

  if (isNotesLoading || isUserLoading) {
    return (
      <motion.div
        initial={{ opacity: 0 }}
        animate={{ opacity: 1 }}
        exit={{ opacity: 0 }}
        className="flex items-center justify-center min-h-screen bg-base-200"
      >
        <div className="flex flex-col items-center space-y-3">
          <span className="loading loading-spinner loading-lg text-success"></span>
          <p className="text-success text-lg font-medium">
            Loading your notes...
          </p>
        </div>
      </motion.div>
    );
  }

  if (isNotesError) {
    return (
      <div className="flex items-center justify-center min-h-screen bg-base-200 text-error">
        Error loading notes: {notesError.message}
      </div>
    );
  }

  return (
    <div className="bg-base-200 min-h-screen p-8">
      <h1 className="text-2xl md:text-3xl lg:text-4xl font-bold mb-8 text-success">
        Your Notes
      </h1>

      {/* Create Note Section */}
      <CreateNoteSection
        createNoteMutationIsPending={createNoteMutation.isPending}
        handleCreateNote={handleCreateNote}
        handleUpdateNote={handleUpdateNote}
        mode={mode}
        mutationMode={mutationMode}
        newNoteContent={newNoteContent}
        newNotePinned={newNotePinned}
        newNoteTitle={newNoteTitle}
        resetForm={resetForm}
        setMode={setMode}
        setNewNoteContent={setNewNoteContent}
        setNewNotePinned={setNewNotePinned}
        setNewNoteTitle={setNewNoteTitle}
        updateNoteMutationIsPending={updateNoteMutation.isPending}
      />

      {notes.length === 0 ? (
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.5 }}
          className="text-center py-16 bg-base-100 rounded-lg shadow-md"
        >
          <p className="text-lg text-base-content/80">
            No notes yet. Click "New Note" to get started!
          </p>
        </motion.div>
      ) : (
        <motion.div
          layout
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.5 }}
          className="flex flex-col gap-4"
        >
          <div>
            <input
              type="text"
              placeholder="Search Between Notes"
              value={searchTxt}
              onChange={(e) => setSearchTxt(e.target.value)}
              className="input outline-none focus:input-success w-full placeholder:text-success"
            />
            {searchTxt.length > 0 && (
              <div className="text-right text-xs mt-2 text-base-content/70">
                {filteredNotes.length} matched note
                {filteredNotes.length > 1 ? "s" : ""}
              </div>
            )}
          </div>
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            {filteredNotes.map((note) => (
              <NoteItem
                note={note}
                deleteNoteMutationIsPending={deleteNoteMutation.isPending}
                goToUpdateMode={goToUpdateMode}
                openDeleteModal={openDeleteModal}
                key={note.id}
              />
            ))}
          </div>
        </motion.div>
      )}
      {isDeleteModalOpen && noteToDeleteId && (
        <DeleteConfirmationModal
          closeDeleteModal={closeDeleteModal}
          handleDeleteNote={handleDeleteNote}
          deleteNoteMutationIsPending={deleteNoteMutation.isPending}
        />
      )}
    </div>
  );
};

export default Home;
