/**
 * @param {number[]} nums
 * @param {number} target
 * @return {number[]}
 */
var twoSum = function (nums, target) {
  const map = new Map();

  for (let idx = 0; idx < nums.length; idx++) {
    const num = nums[idx];
    const complement = target - num;

    if (map.has(complement)) {
      return [map.get(complement), idx];
    }

    map.set(num, idx);
  }
};
