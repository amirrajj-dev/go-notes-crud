import { useMutation, useQueryClient } from "@tanstack/react-query";
import type { Note, UpdateNoteRequest } from "../../types/note.type";
import { api } from "../../api/api.helper";
import type { ApiResponse, ErrorResponse } from "../../types/api.type";
import { toast } from "sonner";
import type { AxiosError } from "axios";

export const useUpdateNote = (noteId: string) => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({
      noteId,
      data,
    }: {
      noteId: string;
      data: UpdateNoteRequest;
    }) => api.updateNote(noteId, data),
    onMutate: async ({ noteId, data }) => {
      await queryClient.cancelQueries({ queryKey: ["notes", noteId] });
      await queryClient.cancelQueries({ queryKey: ["notes"] });
      const previousNotes = queryClient.getQueryData<ApiResponse<Note[]>>([
        "notes",
      ]);
      const previousNote = queryClient.getQueryData<ApiResponse<Note>>([
        "notes",
        noteId,
      ]);

      const updates: UpdateNoteRequest = {};

      if (data.title?.trim()) {
        updates.title = data.title;
      }

      if (data.content?.trim()) {
        updates.content = data.content;
      }

      if (data.pinned) {
        updates.pinned = data.pinned;
      }

      if (Object.keys(updates).length === 0) {
        throw new Error("No valid updates provided");
      }

      queryClient.setQueryData<ApiResponse<Note[]>>(["notes"], (old) => {
        if (!old?.data) return old;
        return {
          ...old,
          data: old.data.map((note) =>
            note.id === noteId
              ? { ...note, ...updates, updated_at: new Date().toISOString() }
              : note,
          ),
        };
      });

      queryClient.setQueryData<ApiResponse<Note>>(["note", noteId], (old) => {
        if (!old?.data) return old;
        return {
          ...old,
          data: {
            ...old.data,
            ...updates,
            updated_at: new Date().toISOString(),
          },
        };
      });
      return { previousNote, previousNotes };
    },
    onSuccess: (response) => {
      console.log(response , noteId);
      toast.success("note updated succesfully");
      queryClient.setQueryData<ApiResponse<Note[]>>(["notes"], (old) => {
        if (!old?.data) return old;
        return {
          ...old,
          data: old.data.map((note) =>
            note.id === response.data?.id && response.data ? response.data : note,
          ),
        };
      });

      queryClient.setQueryData<ApiResponse<Note>>(
        ["note", noteId],
        () => response,
      );
    },
    onError: (error : AxiosError, _variables, context) => {
      queryClient.setQueryData(["notes"], context?.previousNotes);
      queryClient.setQueryData(["note", noteId], context?.previousNote);
      toast.error((error.response?.data as ErrorResponse).error || error.message || "Failed to update product");
    },
  });
};
