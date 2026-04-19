func hasDuplicate(nums []int) bool {
    if len(nums) < 2 {
        return false
    }

    coll := make(map[int]struct{}, len(nums))

    for _, num := range nums {
        if _, ok := coll[num]; ok {
            return true
        }

        coll[num] = struct{}{}
    }

    return false
}
