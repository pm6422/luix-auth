import { useCallback, useMemo, useRef, useState } from "react";
import {
  Button,
  ConfirmDialog,
  CopyButton,
  DropdownMenuItem,
  getErrorMessage,
  StatusBadge,
} from "@luixtech/ui";
import {
  CrudPageLayout,
  DataTableColumnHeader,
  DataTableFacetedFilter,
  type CrudColumnDef,
} from "@luixtech/ui/table";
import {
  ArrowsClockwiseIcon,
  PencilSimpleIcon,
  PlusIcon,
  TrashIcon,
} from "@phosphor-icons/react";
import { toast } from "sonner";
import {
  applicationsApi,
  type Application,
  type ApplicationSecret,
} from "@/lib/api";
import { useAuth } from "@/lib/auth-context";
import { RowActionsMenu } from "@/components/row-actions-menu";
import { useClientCrudTable } from "@/hooks/use-crud-table";
import { EditApplicationDialog, TYPE_OPTIONS } from "./edit-dialog";
import { SecretDialog } from "./secret-dialog";

function matchesApplication(application: Application, term: string): boolean {
  return [application.name, application.description, application.clientId].some(
    (value) => value?.toLowerCase().includes(term),
  );
}

export function ApplicationManagement() {
  const { formatTime } = useAuth();
  const [secret, setSecret] = useState<ApplicationSecret | null>(null);
  const refreshRef = useRef<() => void>(() => {});
  const deleteRef = useRef<(id: string) => Promise<void>>(async () => {});

  const rotateSecret = useCallback(async (id: string) => {
    try {
      setSecret(await applicationsApi.rotateSecret(id));
    } catch (err) {
      toast.error(getErrorMessage(err));
    }
  }, []);

  const columns = useMemo<CrudColumnDef<Application>[]>(
    () => [
      {
        accessorKey: "name",
        header: ({ column }) => (
          <DataTableColumnHeader column={column} title="Application" />
        ),
        cell: ({ row }) => (
          <div className="flex max-w-[280px] min-w-[160px] flex-col">
            <span className="truncate text-sm font-semibold">
              {row.original.name}
            </span>
            <span className="truncate text-xs text-muted-foreground">
              {row.original.description}
            </span>
          </div>
        ),
      },
      {
        accessorKey: "type",
        header: ({ column }) => (
          <DataTableColumnHeader column={column} title="Type" />
        ),
        cell: ({ row }) => (
          <StatusBadge tone="neutral">{row.original.type}</StatusBadge>
        ),
      },
      {
        accessorKey: "clientId",
        header: ({ column }) => (
          <DataTableColumnHeader column={column} title="Client ID" />
        ),
        cell: ({ row }) => (
          <div className="flex items-center gap-1">
            <code className="max-w-[180px] truncate font-mono text-xs">
              {row.original.clientId}
            </code>
            <CopyButton value={row.original.clientId} label="Copy client ID" />
          </div>
        ),
      },
      {
        accessorKey: "createdAt",
        header: ({ column }) => (
          <DataTableColumnHeader column={column} title="Created At" />
        ),
        cell: ({ row }) => (
          <div className="w-[140px] text-xs text-muted-foreground tabular-nums">
            {formatTime(row.original.createdAt)}
          </div>
        ),
      },
      {
        accessorKey: "enabled",
        header: ({ column }) => (
          <DataTableColumnHeader column={column} title="Status" />
        ),
        cell: ({ row }) => (
          <StatusBadge tone={row.original.enabled ? "emerald" : "rose"}>
            {row.original.enabled ? "Enabled" : "Disabled"}
          </StatusBadge>
        ),
      },
      {
        id: "actions",
        header: () => (
          <div className="pr-2 text-right text-xs font-medium text-muted-foreground">
            Actions
          </div>
        ),
        cell: ({ row }) => {
          const application = row.original;
          return (
            <RowActionsMenu name={application.name}>
              {(close) => (
                <>
                  <EditApplicationDialog
                    application={application}
                    onSaved={() => {
                      close();
                      refreshRef.current();
                    }}
                  >
                    <DropdownMenuItem
                      onSelect={(e) => e.preventDefault()}
                      className="gap-2 text-xs"
                    >
                      <PencilSimpleIcon size={14} /> Edit Application
                    </DropdownMenuItem>
                  </EditApplicationDialog>
                  {application.type !== "SPA" && (
                    <ConfirmDialog
                      title="Replace Secret"
                      message={`The current secret of ${application.name} stops working immediately.`}
                      onClickYes={async () => {
                        await rotateSecret(application.id);
                        close();
                      }}
                      variant="warning"
                      confirmText="Replace"
                    >
                      <DropdownMenuItem
                        onSelect={(e) => e.preventDefault()}
                        className="gap-2 text-xs"
                      >
                        <ArrowsClockwiseIcon weight="regular" size={14} />
                        Replace Secret
                      </DropdownMenuItem>
                    </ConfirmDialog>
                  )}
                  <ConfirmDialog
                    title="Delete Application"
                    message={`Nobody can sign in to ${application.name} any more.`}
                    onClickYes={async () => {
                      await deleteRef.current(application.id);
                      close();
                    }}
                    variant="destructive"
                    confirmText="Delete"
                  >
                    <DropdownMenuItem
                      onSelect={(e) => e.preventDefault()}
                      className="gap-2 text-xs text-destructive focus:text-destructive"
                    >
                      <TrashIcon size={14} /> Delete Application
                    </DropdownMenuItem>
                  </ConfirmDialog>
                </>
              )}
            </RowActionsMenu>
          );
        },
      },
    ],
    [formatTime, rotateSecret],
  );

  const { table, loading, pagination, filters, handlers } =
    useClientCrudTable<Application>({
      columns,
      fetchAll: applicationsApi.list,
      deleteEntity: applicationsApi.delete,
      searchMatcher: matchesApplication,
      entityName: "Application",
    });

  refreshRef.current = handlers.handleRefresh;
  deleteRef.current = handlers.handleDelete;

  return (
    <>
      <CrudPageLayout
        title="Applications"
        description="Applications that sign in their users with Luix Auth, or call APIs with its tokens."
        entityName="Application"
        table={table}
        loading={loading}
        pagination={pagination}
        filters={filters}
        filterPopover={(tbl) => (
          <DataTableFacetedFilter
            column={tbl.getColumn("type")}
            title="Type"
            options={TYPE_OPTIONS}
          />
        )}
        createDialog={
          <EditApplicationDialog
            onSaved={handlers.handleRefresh}
            onCreated={setSecret}
          >
            <Button size="sm" className="h-8 text-xs">
              <PlusIcon weight="regular" size={16} />
              Add Application
            </Button>
          </EditApplicationDialog>
        }
        onRefresh={handlers.handleRefresh}
      />
      <SecretDialog secret={secret} onClose={() => setSecret(null)} />
    </>
  );
}
