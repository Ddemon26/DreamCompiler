#include <assert.h>
#include "../../src/runtime/memory/memory.c"
#include "../../src/runtime/extensions/custom.h"

static size_t copies, joins, releases;
static int checking_identity;
static size_t expected_joins;
static void *original;
static const char *borrowed_backing;
static char *borrowed_slot, *borrowed_join;
static const char *chain_backing, *chain_input;
static char *chain_allocations[9];
static size_t chain_depth;
static int snapshot_checked;
static const char *const join_text[] = {
    "startowned", "outer-startowned", "third-outer-startowned", "fourth-third-outer-startowned",
};
static char *join[sizeof join_text / sizeof join_text[0]];

static void check_chain_backing(void) {
    assert(dr_head && (void *)(dr_head + 1) == chain_backing &&
           dr_head->next == NULL && dr_head->refcount == 1 &&
           strcmp(chain_backing, "backing") == 0);
}

static char *checked_concat(const char *left, const char *right) {
    char *result = dream_concat(left, right);
    if (chain_backing) {
        const char *const values[] = {
            chain_input ? "left-backing" : "left-",
            chain_input ? "outer-left-backing" : "outer-left-",
            chain_input ? "third-outer-left-backing" : "third-outer-left-",
            chain_input ? "fourth-third-outer-left-backing" : "fourth-third-outer-left-",
        };
        assert(copies == chain_depth && joins < chain_depth);
        assert(left == chain_allocations[chain_depth - 1 - joins]);
        if (joins == 0) {
            assert(chain_input ? right == chain_input : right && right[0] == '\0');
        } else {
            assert(right == chain_allocations[chain_depth + joins - 1]);
        }
        assert(result && strcmp(result, values[joins]) == 0);
        assert(dr_head && (void *)(dr_head + 1) == result && dr_head->refcount == 1);
        chain_allocations[copies + joins++] = result;
    }
    if (borrowed_backing) {
        assert(left == borrowed_slot && borrowed_join == NULL);
        assert(dr_head && (void *)(dr_head + 1) == result && dr_head->refcount == 1);
        assert(joins < 2);
        if (joins == 0) {
            assert(right == borrowed_backing && strcmp(result, "left-backing") == 0);
        } else {
            assert(right && right[0] == '\0' && strcmp(result, "left-") == 0);
        }
        borrowed_join = result;
        joins++;
    }
    if (expected_joins) {
        assert(joins < expected_joins && join[joins] == NULL && result);
        assert(strcmp(result, join_text[joins]) == 0);
        assert(dr_head && (void *)(dr_head + 1) == result && dr_head->refcount == 1);
        join[joins++] = result;
    }
    return result;
}

static char *checked_copy(const char *source) {
    if (chain_backing && joins == chain_depth) {
        assert(releases == 2 * chain_depth && "release the original final identity join before the next statement");
        assert(!snapshot_checked && source == chain_input);
        check_chain_backing();
        snapshot_checked = 1;
    }
    if (borrowed_backing) {
        assert(borrowed_slot == NULL && borrowed_join == NULL &&
               "release the original borrowed-append join before the next call");
        assert(dr_head && (void *)(dr_head + 1) == borrowed_backing &&
               dr_head->next == NULL && dr_head->refcount == 1);
    }
    char *ptr = dream_string_copy(source);
    if (ptr) {
        if (chain_backing) {
            assert(copies + joins < sizeof chain_allocations / sizeof chain_allocations[0]);
            chain_allocations[copies + joins] = ptr;
        }
        copies++;
        if (borrowed_backing) borrowed_slot = ptr;
        if (checking_identity) {
            assert(original == NULL && dr_head && dr_head->next == NULL);
            assert((void *)(dr_head + 1) == ptr);
            original = ptr;
        }
    }
    return ptr;
}

static void checked_release(void *ptr) {
    if (!ptr) return;
    DrRef *ref = dr_head;
    while (ref && (void *)(ref + 1) != ptr) ref = ref->next;
    assert(ref && ref->refcount == 1);
    if (chain_backing) {
        // Allocation order is outer-to-inner slots, inner-to-outer joins, then snapshot.
        static const size_t second_order[] = {1, 0, 2, 3, 4};
        static const size_t third_order[] = {2, 1, 3, 0, 4, 5, 6};
        static const size_t fourth_order[] = {3, 2, 4, 1, 5, 0, 6, 7, 8};
        const size_t *const orders[] = {second_order, third_order, fourth_order};
        assert(releases <= 2 * chain_depth);
        assert(ptr == chain_allocations[orders[chain_depth - 2][releases]] && ptr != chain_backing);
    }
    if (borrowed_backing) {
        if (borrowed_slot) {
            assert(ptr == borrowed_slot && borrowed_join);
            borrowed_slot = NULL;
        } else {
            assert(ptr == borrowed_join && ref == dr_head && ref->next &&
                   (void *)(ref->next + 1) == borrowed_backing && ref->next->next == NULL);
            borrowed_join = NULL;
        }
    }
    if (checking_identity) {
        assert(ptr == original);
        original = NULL;
    }
    if (expected_joins && releases >= 3 && releases < 2 * expected_joins && releases % 2 == 1) {
        // Each outer append releases its slot, then the original inner join.
        size_t inner = (releases - 3) / 2;
        assert(ptr == join[inner]);
        join[inner] = NULL;
    }
    if (expected_joins && releases == 2 * expected_joins) {
        // Both operands must be gone when the original final join is released.
        assert(joins == expected_joins && ptr == join[joins - 1]);
        assert(ref == dr_head && ref->next == NULL);
        join[joins - 1] = NULL;
    }
    releases++;
    dr_release(ptr);
}

static void checked_shutdown(void) {
    assert(dr_head == NULL);
    dr_release_all();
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
    checking_identity = 1;
    for (size_t i = 0; i < 10000; i++) {
        DREAM_IDENTITY_PROBE();
        assert(copies == i + 1 && releases == i + 1);
        assert(original == NULL && dr_head == NULL);
    }
    checking_identity = 0;
    int (*const probes[])(void) = {
        DREAM_JOIN_DISCARD_PROBE, DREAM_NESTED_JOIN_DISCARD_PROBE, DREAM_TRIPLE_JOIN_DISCARD_PROBE,
        DREAM_FOURTH_JOIN_DISCARD_PROBE,
    };
    for (expected_joins = 1; expected_joins <= sizeof probes / sizeof probes[0]; expected_joins++) {
        for (size_t i = 0; i < 10000; i++) {
            copies = joins = releases = 0;
            int count = probes[expected_joins - 1]();
            assert(count == 1);
            assert(dr_head == NULL && "discard the original final join before returning");
            for (size_t j = 0; j < expected_joins; j++) {
                assert(join[j] == NULL);
            }
            assert(copies == expected_joins + 1 && joins == expected_joins &&
                   releases == 2 * expected_joins + 1);
        }
    }
    expected_joins = 0;
    char *backing = dream_string_copy("backing");
    assert(backing);
    borrowed_backing = backing;
    for (size_t i = 0; i < 10000; i++) {
        copies = joins = releases = 0;
        assert(DREAM_BORROWED_JOIN_DISCARD_PROBE(backing) == 2);
        assert(copies == 2 && joins == 2 && releases == 4);
        assert(borrowed_slot == NULL && borrowed_join == NULL);
        assert(dr_head && (void *)(dr_head + 1) == backing &&
               dr_head->next == NULL && dr_head->refcount == 1 && strcmp(backing, "backing") == 0);
    }
    borrowed_backing = NULL;
    chain_backing = backing;
    int (*const chain_probes[])(const char *) = {
        DREAM_SECOND_BORROWED_JOIN_DISCARD_PROBE, DREAM_THIRD_BORROWED_JOIN_DISCARD_PROBE,
        DREAM_FOURTH_BORROWED_JOIN_DISCARD_PROBE,
    };
    for (size_t probe = 0; probe < sizeof chain_probes / sizeof chain_probes[0]; probe++) {
        chain_depth = probe + 2;
        for (size_t i = 0; i <= 10000; i++) {
            chain_input = i < 10000 ? backing : NULL;
            copies = joins = releases = snapshot_checked = 0;
            assert(chain_probes[probe](chain_input) == 1);
            assert(snapshot_checked && joins == chain_depth);
            assert(copies == chain_depth + (chain_input != NULL));
            assert(releases == 2 * chain_depth + (chain_input != NULL));
            check_chain_backing();
        }
    }
    chain_backing = NULL;
    dr_release(backing);
    assert(dr_head == NULL);
    copies = releases = 0;
    assert(dream_entry_main() == 0);
    assert(copies == 30 + 3 + 5 + 7 + 9 && releases == 40 + 5 + 9 + 13 + 17 && dr_head == NULL);
    return 0;
}
