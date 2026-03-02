const std = @import("std");
const widget_core = @import("widget_core");
const Allocator = std.mem.Allocator;

/// The Clock widget metadata.
pub const Meta = widget_core.Meta{
    .type_string = "clock_widget",
    .display_name = "Time Hub",
    .description = "A clock with an integrated timer.",
    .icon = "clock",
    .default_interval_s = 60,
    .factory = create,
};

/// The concrete ClockWidget implementation.
pub const ClockWidget = struct {
    base: widget_core.BaseActor,
    
    pub fn init(allocator: Allocator, id: []const u8) !*ClockWidget {
        const self = try allocator.create(ClockWidget);
        self.* = .{
            .base = try widget_core.BaseActor.init(allocator, id, "clock_widget"),
        };
        return self;
    }

    pub fn deinit(ctx: *anyopaque) void {
        const self: *ClockWidget = @ptrCast(@alignCast(ctx));
        const allocator = self.base.allocator;
        self.base.deinit();
        allocator.destroy(self);
    }

    pub fn render(ctx: *anyopaque, allocator: Allocator) anyerror![]const u8 {
        _ = ctx;
        return try std.fmt.allocPrint(allocator, 
            \\ <div class="widget-actual-content">
            \\   <div class="p-4 text-centered">
            \\     <h2 class="text-xl font-bold">Time Hub</h2>
            \\     <p class="text-sm opacity-70">Migrated to Zig</p>
            \\   </div>
            \\ </div>
        , .{});
    }

    pub fn refresh(ctx: *anyopaque) anyerror!void {
        const self: *ClockWidget = @ptrCast(@alignCast(ctx));
        // Temporary: hardcoded until timestamp API is confirmed
        self.base.last_updated_s = 123456789;
    }

    pub fn process(ctx: *anyopaque, action: []const u8, params: std.StringHashMap([]const u8)) anyerror!void {
        _ = ctx; _ = action; _ = params;
    }
};

/// Factory function matching widget_core.Meta.factory signature.
fn create(allocator: Allocator, id: []const u8) anyerror!widget_core.WidgetInstance {
    const ptr = try ClockWidget.init(allocator, id);
    return widget_core.WidgetInstance{
        .ptr = ptr,
        .vtable = &.{
            .deinit = ClockWidget.deinit,
            .render = ClockWidget.render,
            .refresh = ClockWidget.refresh,
            .process = ClockWidget.process,
        },
    };
}
