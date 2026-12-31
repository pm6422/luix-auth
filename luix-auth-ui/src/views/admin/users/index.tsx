import { useCallback, useMemo, useRef } from "react";
import {
  Button,
  Checkbox,
  ConfirmDialog,
  DefaultAvatar,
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
  PencilSimpleIcon,
  PlusIcon,
  TrashIcon,
} from "@phosphor-icons/react";
import { toast } from "sonner";
import { usersApi, type User } from "@/lib/api";
import { useAuth } from "@/lib/auth-context";
import { RowActionsMenu } from "@/components/row-actions-menu";
import { useClientCrudTable } from "@/hooks/use-crud-table";
import { EditUserDialog, ROLE_OPTIONS } from "./edit-dialog";

function matchesUser(user: User, term: string): boolean {
  return [user.username, user.name, user.email].some((value) =>
    value?.toLowerCase().includes(term),
  );
}

export function UserManagement() {
  const { user: currentUser, formatTime } = useAuth();
  const refreshRef = useRef<() => void>(() => {});
  const deleteRef = useRef<(id: string) => Promise<void>>(async () => {});

  const toggleStatus = useCallback(async (user: User) => {
    try {
      await usersApi.update(user.id, { enabled: !user.enabled });
      toast.success(`User ${user.enabled ? "disabled" : "enabled"}`);
      refreshRef.current();
    } catch (err) {
      toast.error(getErrorMessage(err));
    }
  }, []);

  const columns = useMemo<CrudColumnDef<User>[]>(
    () => [
      {
        id: "select",
        header: ({ table }) => {
          const rows = table
            .getRowModel()
            .rows.filter((row) => row.original.id !== currentUser?.id);
          const selected = rows.filter((row) => row.getIsSelected()).length;
          return (
            <Checkbox
              checked={
                selected > 0 && (selected === rows.length || "indeterminate")
              }
              disabled={rows.length === 0}
              onCheckedChange={(value) =>
                rows.forEach((row) => row.toggleSelected(!!value))
              }
              aria-label="Select all"
              className="translate-y-[2px]"
            />
          );
        },
        cell: ({ row }) => (
          <Checkbox
            checked={row.getIsSelected()}
            disabled={row.original.id === currentUser?.id}
            onCheckedChange={(value) => row.toggleSelected(!!value)}
            aria-label="Select row"
            className="translate-y-[2px]"
          />
        ),
        enableSorting: false,
        enableHiding: false,
      },
      {
        accessorKey: "username",
        header: ({ column }) => (
          <DataTableColumnHeader column={column} title="User" />
        ),
        cell: ({ row }) => {
          const user = row.original;
          return (
            <div className="flex min-w-[180px] items-center gap-3">
              <div className="flex size-8 shrink-0 items-center justify-center overflow-hidden rounded-full">
                {user.picture ? (
                  <img
                    src={user.picture}
                    alt=""
                    referrerPolicy="no-referrer"
                    className="h-full w-full object-cover"
                  />
                ) : (
                  <DefaultAvatar />
                )}
              </div>
              <div className="flex min-w-0 flex-col">
                <div className="flex items-center gap-1.5">
                  <span className="truncate text-sm font-semibold">
                    {user.name}
                  </span>
                  {user.id === currentUser?.id && (
                    <StatusBadge tone="blue">You</StatusBadge>
                  )}
                </div>
                <span className="truncate text-xs text-muted-foreground">
                  {[user.name !== user.username && user.username, user.email]
                    .filter(Boolean)
                    .join(" · ")}
                </span>
              </div>
            </div>
          );
        },
      },
      {
        accessorKey: "roleIds",
        header: ({ column }) => (
          <DataTableColumnHeader column={column} title="Role" />
        ),
        cell: ({ row }) => (
          <StatusBadge tone="neutral">
            {row.original.roleIds[0].replace("ROLE_", "")}
          </StatusBadge>
        ),
      },
      {
        accessorKey: "lastSignInAt",
        header: ({ column }) => (
          <DataTableColumnHeader column={column} title="Last Sign-In" />
        ),
        cell: ({ row }) => (
          <div className="w-[140px] text-xs text-muted-foreground tabular-nums">
            {formatTime(row.original.lastSignInAt)}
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
        cell: ({ row }) => {
          const user = row.original;
          const badge = (
            <StatusBadge tone={user.enabled ? "emerald" : "rose"}>
              {user.enabled ? "Enabled" : "Disabled"}
            </StatusBadge>
          );
          if (user.id === currentUser?.id) return badge;
          return (
            <ConfirmDialog
              title={user.enabled ? "Disable User" : "Enable User"}
              message={
                user.enabled
                  ? `${user.name} is signed out and cannot sign in to any application.`
                  : `${user.name} can sign in again.`
              }
              onClickYes={() => toggleStatus(user)}
              variant={user.enabled ? "warning" : "success"}
              confirmText={user.enabled ? "Disable" : "Enable"}
            >
              {/* A button, so that it works with the keyboard too */}
              <button type="button" className="cursor-pointer">
                {badge}
              </button>
            </ConfirmDialog>
          );
        },
      },
      {
        id: "actions",
        header: () => (
          <div className="pr-2 text-right text-xs font-medium text-muted-foreground">
            Actions
          </div>
        ),
        cell: ({ row }) => {
          const user = row.original;
          return (
            <RowActionsMenu name={user.name}>
              {(close) => (
                <>
                  <EditUserDialog
                    user={user}
                    onSaved={() => {
                      close();
                      refreshRef.current();
                    }}
                  >
                    <DropdownMenuItem
                      onSelect={(e) => e.preventDefault()}
                      className="gap-2 text-xs"
                    >
                      <PencilSimpleIcon size={14} /> Edit User
                    </DropdownMenuItem>
                  </EditUserDialog>
                  {user.id !== currentUser?.id && (
                    <ConfirmDialog
                      title="Delete User"
                      message={`Are you sure you want to delete user ${user.name}?`}
                      onClickYes={async () => {
                        await deleteRef.current(user.id);
                        close();
                      }}
                      variant="destructive"
                      confirmText="Delete"
                    >
                      <DropdownMenuItem
                        onSelect={(e) => e.preventDefault()}
                        className="gap-2 text-xs text-destructive focus:text-destructive"
                      >
                        <TrashIcon size={14} /> Delete User
                      </DropdownMenuItem>
                    </ConfirmDialog>
                  )}
                </>
              )}
            </RowActionsMenu>
          );
        },
      },
    ],
    [currentUser?.id, formatTime, toggleStatus],
  );

  const { table, loading, pagination, filters, handlers } =
    useClientCrudTable<User>({
      columns,
      fetchAll: usersApi.list,
      deleteEntity: usersApi.delete,
      batchDeleteEntities: usersApi.batchDelete,
      searchMatcher: matchesUser,
      entityName: "User",
    });

  refreshRef.current = handlers.handleRefresh;
  deleteRef.current = handlers.handleDelete;

  const updateStatus = async (ids: string[], enabled: boolean) => {
    try {
      const { affectedCount } = await usersApi.batchUpdateStatus(ids, enabled);
      toast.success(`Updated status for ${affectedCount} user(s)`);
      handlers.clearSelection();
      handlers.handleRefresh();
    } catch (err) {
      toast.error(getErrorMessage(err));
    }
  };

  return (
    <CrudPageLayout
      title="Users"
      description="Who can sign in, here and in the applications."
      entityName="User"
      table={table}
      loading={loading}
      pagination={pagination}
      filters={filters}
      filterPopover={(tbl) => (
        <>
          <DataTableFacetedFilter
            column={tbl.getColumn("roleIds")}
            title="Role"
            options={ROLE_OPTIONS}
          />
          <DataTableFacetedFilter
            column={tbl.getColumn("enabled")}
            title="Status"
            options={[
              { label: "Enabled", value: "true" },
              { label: "Disabled", value: "false" },
            ]}
          />
        </>
      )}
      createDialog={
        <EditUserDialog onSaved={handlers.handleRefresh}>
          <Button size="sm" className="h-8 text-xs">
            <PlusIcon weight="regular" size={16} />
            Add User
          </Button>
        </EditUserDialog>
      }
      onRefresh={handlers.handleRefresh}
      onBatchDelete={handlers.handleBatchDelete}
      onBatchUpdateStatus={updateStatus}
      statusOptions={{ enableLabel: "Enable", disableLabel: "Disable" }}
    />
  );
}
