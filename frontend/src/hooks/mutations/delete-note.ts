import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "../../api/api.helper";
import type { ApiResponse, ErrorResponse } from "../../types/api.type";
import type { Note } from "../../types/note.type";
import { toast } from "sonner";
import type { AxiosError } from "axios";

export const useDeleteNote = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (noteId : string) => api.deleteNote(noteId),
    onMutate: async (noteId : string) => {
      await queryClient.cancelQueries({ queryKey: ["notes"] });
      const previousNotes = queryClient.getQueryData<ApiResponse<Note[]>>([
        "notes",
      ]);
      queryClient.setQueryData<ApiResponse<Note[]>>(["notes"], (old) => {
        if (!old?.data) return old;
        return {
          ...old,
          data: old.data.filter((note) => note.id !== noteId),
        };
      });

      return { previousNotes };
    },
    onSuccess: (_, noteId: string) => {
      toast.success("note deleted succesfully");
      queryClient.removeQueries({ queryKey: ["note", noteId] });

      queryClient.invalidateQueries({ queryKey: ["notes"] });
    },
    onError: (error : AxiosError, _noteId, context) => {
      queryClient.setQueryData(["notes"], context?.previousNotes);
      toast.error((error.response?.data as ErrorResponse).error || error.message || "failed to delete note");
    },
  });
};
