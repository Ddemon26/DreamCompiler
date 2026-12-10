#include <assert.h>
#include "../../src/runtime/memory/memory.c"
#include "../../src/runtime/extensions/custom.h"
static size_t copies, joins, releases, peak;
static int identity_probe, join_assignment_probe, nested_join_assignment_probe;
static int triple_join_assignment_probe, fourth_join_assignment_probe;
static int borrowed_join_assignment_probe;
static int second_join_assignment_probe;
static const char *second_join_backing;
static int third_join_assignment_probe;
static const char *third_join_backing;
static int fourth_borrowed_join_assignment_probe;
static const char *fourth_borrowed_join_backing;
static void *originals[128];
static size_t live_count(void) { size_t n=0; for(DrRef *r=dr_head;r;r=r->next) { assert(r->refcount==1); n++; } return n; }
static void record_allocation(char *ptr) {
    size_t index = copies + joins;
    assert(index < sizeof originals / sizeof originals[0]);
    originals[index] = ptr;
    size_t live = live_count();
    if (live > peak) peak = live;
}
static char *checked_copy(const char *s) {
    char *p=dream_string_copy(s);
    if (p) {
        record_allocation(p);
        copies++;
    }
    return p;
}
static char *checked_concat(const char *left, const char *right) {
    if (fourth_borrowed_join_assignment_probe) {
        const char *const operands[] = {
            originals[0], originals[5], originals[6], originals[7],
            originals[9], originals[14], originals[15], originals[16],
            fourth_borrowed_join_backing, originals[22], originals[23], originals[24]
        };
        assert(joins < sizeof operands / sizeof operands[0]);
        if (operands[joins]) {
            assert(right == operands[joins] && "read the original operand before release");
        } else {
            assert(joins == 8 && right && right[0] == '\0');
        }
    }
    if (third_join_assignment_probe) {
        const char *const operands[] = {
            originals[0], originals[4], originals[5],
            originals[7], originals[11], originals[12],
            third_join_backing, originals[17], originals[18]
        };
        assert(joins < sizeof operands / sizeof operands[0]);
        if (operands[joins]) {
            assert(right == operands[joins] && "read the original operand before release");
        } else {
            assert(joins == 6 && right && right[0] == '\0');
        }
    }
    if (second_join_assignment_probe) {
        const char *const operands[] = {
            originals[0], originals[3], originals[5], originals[8],
            second_join_backing, originals[12]
        };
        assert(joins < sizeof operands / sizeof operands[0]);
        if (operands[joins]) {
            assert(right == operands[joins] && "read the original backing before release");
        } else {
            assert(joins == 4 && right && right[0] == '\0');
        }
    }
    if (borrowed_join_assignment_probe) {
        const char *const backings[] = {originals[0], originals[3], NULL};
        assert(joins < sizeof backings / sizeof backings[0] && "execute each borrowed RHS once");
        if (backings[joins]) {
            assert(right == backings[joins] && "read the current destination backing before release");
            DrRef *ref = dr_head;
            while (ref && (void *)(ref + 1) != right) ref = ref->next;
            assert(ref && ref->refcount == 1);
        } else {
            assert(joins == 2 && right && right[0] == '\0');
        }
    }
    char *ptr = dream_concat(left, right);
    if (fourth_borrowed_join_assignment_probe) {
        const char *const fourth_results[] = {
            "fourth-third-outer-seed-old",
            "fourth-third-outer-seed-new",
            fourth_borrowed_join_backing ? "fourth-third-outer-seed-caller" : "fourth-third-outer-seed-"
        };
        if (joins % 4 == 3)
            assert(strcmp(ptr, fourth_results[joins / 4]) == 0);
    }
    if (third_join_assignment_probe) {
        const char *const values[] = {
            "seed-old", "outer-seed-old", "third-outer-seed-old",
            "seed-new", "outer-seed-new", "third-outer-seed-new",
            third_join_backing ? "seed-caller" : "seed-",
            third_join_backing ? "outer-seed-caller" : "outer-seed-",
            third_join_backing ? "third-outer-seed-caller" : "third-outer-seed-"
        };
        assert(strcmp(ptr, values[joins]) == 0);
    }
    if (second_join_assignment_probe) {
        const char *const values[] = {
            "seed-old", "outer-seed-old", "seed-new", "outer-seed-new",
            second_join_backing ? "seed-caller" : "seed-",
            second_join_backing ? "outer-seed-caller" : "outer-seed-"
        };
        assert(strcmp(ptr, values[joins]) == 0);
    }
    if (borrowed_join_assignment_probe) {
        static const char *const values[] = {"seed-old", "seed-new", "seed-"};
        assert(strcmp(ptr, values[joins]) == 0);
    }
    if (join_assignment_probe) {
        assert(joins < 2 && "execute each joined RHS once");
        assert(strcmp(ptr, joins == 0 ? "oldowned" : "newowned") == 0);
    }
    if (nested_join_assignment_probe) {
        static const char *const values[] = {
            "-inner-owned", "old-inner-owned", "-inner-owned", "new-inner-owned"
        };
        assert(joins < sizeof values / sizeof values[0]);
        assert(strcmp(ptr, values[joins]) == 0);
    }
    if (triple_join_assignment_probe) {
        static const char *const values[] = {
            "-inner-owned", "-outer-inner-owned", "old-outer-inner-owned",
            "-inner-owned", "-outer-inner-owned", "new-outer-inner-owned"
        };
        assert(joins < sizeof values / sizeof values[0]);
        assert(strcmp(ptr, values[joins]) == 0);
    }
    if (fourth_join_assignment_probe) {
        static const char *const values[] = {
            "-inner-owned", "-outer-inner-owned", "-third-outer-inner-owned",
            "old-third-outer-inner-owned", "-inner-owned", "-outer-inner-owned",
            "-third-outer-inner-owned", "new-third-outer-inner-owned"
        };
        assert(joins < sizeof values / sizeof values[0]);
        assert(strcmp(ptr, values[joins]) == 0);
    }
    record_allocation(ptr);
    joins++;
    return ptr;
}
static void checked_release(void *p) {
    if(!p)return;
    DrRef *r=dr_head; while(r && (void*)(r+1)!=p)r=r->next;
    assert(r && r->refcount==1);
    // Each release consumes a recorded allocation. The probes also check order.
    size_t i=0; while(i<copies+joins && originals[i]!=p)i++;
    assert(i<copies+joins); originals[i]=NULL;
    if(identity_probe) assert(i==releases && "old/current slots release in allocation order");
    if (join_assignment_probe) {
        // First join frees its operands, then old. The nested assignment frees
        // that join, then the second join frees its operands before new.
        static const size_t order[] = {1, 2, 0, 3, 5, 6, 4, 7};
        assert(releases < sizeof order / sizeof order[0]);
        assert(i == order[releases] && "release the original join and post-RHS slot in order");
    }
    if (third_join_assignment_probe) {
        // Release each prefix and intermediate join before the current slot.
        // The nested assignment releases the first final join (6), and scope
        // cleanup releases the last final join (19).
        static const size_t order[] = {
            3, 2, 4, 1, 5, 0, 6, 10, 9, 11, 8, 12, 7, 16, 15, 17, 14, 18, 13, 19
        };
        assert(releases < sizeof order / sizeof order[0]);
        assert(i == order[releases] && "release the original third join and post-RHS slot in order");
    }
    if (fourth_borrowed_join_assignment_probe) {
        // Each call releases four prefixes and three intermediate joins.
        // The nested argument releases the first final join (8) and installs
        // "new" (9), which stays live until the second factory returns.
        static const size_t order[] = {
            4, 3, 5, 2, 6, 1, 7, 0,
            8, 13, 12, 14, 11, 15, 10, 16, 9,
            21, 20, 22, 19, 23, 18, 24, 17, 25
        };
        assert(releases < sizeof order / sizeof order[0]);
        assert(i == order[releases] && "release the original fourth join and post-RHS slot in order");
    }
    if (borrowed_join_assignment_probe) {
        // The inner replacement frees the first join (2). The outer assignment
        // frees the replacement (3) after borrowing it. Scope exit frees the
        // null-input join (7) and the second original join (5).
        static const size_t order[] = {1, 0, 2, 4, 3, 6, 7, 5};
        assert(releases < sizeof order / sizeof order[0]);
        assert(i == order[releases] && "release the original borrowed-operand join");
    }
    if (second_join_assignment_probe) {
        // Each factory releases both prefixes and the first join before
        // replacement releases the slot. The last original join exits scope.
        static const size_t order[] = {2, 1, 3, 0, 4, 7, 6, 8, 5, 11, 10, 12, 9, 13};
        assert(releases < sizeof order / sizeof order[0]);
        assert(i == order[releases] && "release the original join and post-RHS slot in order");
    }
    if (nested_join_assignment_probe) {
        // Release both pairs of append operands before the current target.
        // The nested argument replaces the first original join with "new".
        static const size_t order[] = {2, 3, 1, 4, 0, 5, 8, 9, 7, 10, 6, 11};
        assert(releases < sizeof order / sizeof order[0]);
        assert(i == order[releases] && "release the original join and post-RHS slot in order");
    }
    if (triple_join_assignment_probe) {
        // The nested argument releases the first final join (7). The outer
        // assignment releases the argument's replacement (8) after the call.
        // Scope cleanup releases the second original final join (15).
        static const size_t order[] = {3, 4, 2, 5, 1, 6, 0, 7, 11, 12, 10, 13, 9, 14, 8, 15};
        assert(releases < sizeof order / sizeof order[0]);
        assert(i == order[releases] && "release the original join and post-RHS slot in order");
    }
    if (fourth_join_assignment_probe) {
        // The first factory consumes its operands before releasing old (0).
        // The nested assignment releases the first join (9), and the outer
        // assignment releases new (10) only after the second factory returns.
        static const size_t order[] = {
            4, 5, 3, 6, 2, 7, 1, 8, 0, 9, 14, 15, 13, 16, 12, 17, 11, 18, 10, 19
        };
        assert(releases < sizeof order / sizeof order[0]);
        assert(i == order[releases] && "release the original join and post-RHS slot in order");
    }
    releases++; dr_release(p);
}
static void checked_shutdown(void) {
    assert(live_count()==1); assert(strcmp((char*)(dr_head+1),"global")==0);
    assert((void*)(dr_head+1)==originals[copies+joins-1]);
    checked_release(dr_head+1); assert(dr_head==NULL);
}
#define dream_string_copy checked_copy
#define dream_concat checked_concat
#define dr_release checked_release
#define dr_release_all checked_shutdown
#define main dream_entry_main
#include DREAM_STRING_PROGRAM
#undef main
#undef dr_release_all
#undef dr_release
#undef dream_concat
#undef dream_string_copy
int main(void) {
    identity_probe=1;
    for(size_t i=0;i<10000;i++) {
        copies=releases=peak=0; DREAM_IDENTITY_PROBE();
        assert(copies==11 && releases==11 && peak==2 && dr_head==NULL);
        assert(originals[0]==NULL && originals[1]==NULL);
    }
    identity_probe=0;
    copies=releases=peak=0;
    const char *p=DREAM_TRANSFER_PROBE();
    assert(copies==2 && releases==1 && p==originals[1] && originals[0]==NULL);
    checked_release((void*)p); assert(dr_head==NULL);
    join_assignment_probe = 1;
    for (size_t i = 0; i < 10000; i++) {
        copies = joins = releases = peak = 0;
        DREAM_JOIN_ASSIGNMENT_PROBE();
        assert(copies == 6 && joins == 2 && releases == 8 && peak == 4);
        assert(dr_head == NULL);
    }
    join_assignment_probe = 0;
    nested_join_assignment_probe = 1;
    for (size_t i = 0; i < 10000; i++) {
        copies = joins = releases = peak = 0;
        DREAM_NESTED_JOIN_ASSIGNMENT_PROBE();
        assert(copies == 8 && joins == 4 && releases == 12 && peak == 5);
        assert(dr_head == NULL);
    }
    nested_join_assignment_probe = 0;
    triple_join_assignment_probe = 1;
    for (size_t i = 0; i < 10000; i++) {
        copies = joins = releases = peak = 0;
        DREAM_TRIPLE_JOIN_ASSIGNMENT_PROBE();
        assert(copies == 10 && joins == 6 && releases == 16 && peak == 6);
        assert(dr_head == NULL);
    }
    triple_join_assignment_probe = 0;
    fourth_join_assignment_probe = 1;
    for (size_t i = 0; i < 10000; i++) {
        copies = joins = releases = peak = 0;
        assert(DREAM_FOURTH_JOIN_ASSIGNMENT_PROBE() == 2);
        assert(copies == 12 && joins == 8 && releases == 20 && peak == 7);
        assert(dr_head == NULL);
    }
    fourth_join_assignment_probe = 0;
    borrowed_join_assignment_probe = 1;
    for (size_t i = 0; i < 10000; i++) {
        copies = joins = releases = peak = 0;
        assert(DREAM_BORROWED_JOIN_ASSIGNMENT_PROBE() == 3);
        assert(copies == 5 && joins == 3 && releases == 8 && peak == 3);
        assert(dr_head == NULL);
    }
    borrowed_join_assignment_probe = 0;
    second_join_assignment_probe = 1;
    second_join_backing = dream_string_copy("caller");
    assert(second_join_backing);
    for (size_t i = 0; i < 10000; i++) {
        copies = joins = releases = peak = 0;
        assert(DREAM_SECOND_BORROWED_JOIN_ASSIGNMENT_PROBE(second_join_backing) == 3);
        assert(copies == 8 && joins == 6 && releases == 14 && peak == 5);
        assert(live_count() == 1 && (void *)(dr_head + 1) == second_join_backing);
        assert(strcmp(second_join_backing, "caller") == 0);
    }
    dr_release((void *)second_join_backing);
    second_join_backing = NULL;
    copies = joins = releases = peak = 0;
    assert(DREAM_SECOND_BORROWED_JOIN_ASSIGNMENT_PROBE(NULL) == 3);
    assert(copies == 8 && joins == 6 && releases == 14 && peak == 4 && dr_head == NULL);
    second_join_assignment_probe = 0;
    third_join_assignment_probe = 1;
    third_join_backing = dream_string_copy("caller");
    assert(third_join_backing);
    for (size_t i = 0; i < 10000; i++) {
        copies = joins = releases = peak = 0;
        assert(DREAM_THIRD_BORROWED_JOIN_ASSIGNMENT_PROBE(third_join_backing) == 3);
        assert(copies == 11 && joins == 9 && releases == 20 && peak == 6);
        assert(live_count() == 1 && (void *)(dr_head + 1) == third_join_backing);
        assert(strcmp(third_join_backing, "caller") == 0);
    }
    dr_release((void *)third_join_backing);
    third_join_backing = NULL;
    copies = joins = releases = peak = 0;
    assert(DREAM_THIRD_BORROWED_JOIN_ASSIGNMENT_PROBE(NULL) == 3);
    assert(copies == 11 && joins == 9 && releases == 20 && peak == 5 && dr_head == NULL);
    third_join_assignment_probe = 0;
    fourth_borrowed_join_assignment_probe = 1;
    fourth_borrowed_join_backing = dream_string_copy("caller");
    assert(fourth_borrowed_join_backing);
    for (size_t i = 0; i < 10000; i++) {
        copies = joins = releases = peak = 0;
        assert(DREAM_FOURTH_BORROWED_JOIN_ASSIGNMENT_PROBE(fourth_borrowed_join_backing) == 3);
        assert(copies == 14 && joins == 12 && releases == 26 && peak == 7);
        assert(live_count() == 1 && (void *)(dr_head + 1) == fourth_borrowed_join_backing);
        assert(strcmp(fourth_borrowed_join_backing, "caller") == 0);
    }
    dr_release((void *)fourth_borrowed_join_backing);
    fourth_borrowed_join_backing = NULL;
    copies = joins = releases = peak = 0;
    assert(DREAM_FOURTH_BORROWED_JOIN_ASSIGNMENT_PROBE(NULL) == 3);
    assert(copies == 14 && joins == 12 && releases == 26 && peak == 6 && dr_head == NULL);
    fourth_borrowed_join_assignment_probe = 0;
    copies = joins = releases = peak = 0;
    assert(dream_entry_main() == 0);
    assert(dr_head == NULL && copies == 45 && joins == 17 && releases == 62);
    return 0;
}
