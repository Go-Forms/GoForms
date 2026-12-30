package goforms

import (
	"slices"
	"strconv"
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// treeNodeCounter hands out unique TreeNode IDs, since widget.Tree needs a
// stable string key (TreeNodeID) per node to drive its ChildUIDs/CreateNode
// callbacks.
var treeNodeCounter int64

func nextTreeNodeID() string {
	return strconv.FormatInt(atomic.AddInt64(&treeNodeCounter, 1), 10)
}

// TreeNode mirrors System.Windows.Forms.TreeNode: a labeled node that may
// hold further child nodes.
type TreeNode struct {
	Text     string
	Children []*TreeNode

	// Tag holds the record or key associated with this node.
	Tag    any
	id     string
	parent *TreeNode
}

// Parent returns the parent node, or nil for a root.
func (n *TreeNode) Parent() *TreeNode { return n.parent }

// treeRootID is the TreeNodeID widget.Tree uses to mean "the root itself",
// mirroring TreeView.Nodes (the top-level collection with no real node).
const treeRootID = ""

// TreeView mirrors System.Windows.Forms.TreeView.
type TreeView struct {
	ControlBase
	w *widget.Tree

	// Nodes mirrors TreeView.Nodes: the root-level nodes.
	Nodes []*TreeNode

	byID        map[string]*TreeNode
	selected    *TreeNode
	updateDepth int
	dirty       bool

	// NodeSelected mirrors TreeView.AfterSelect.
	NodeSelected Event[EventArgs]
}

// NewTreeView mirrors `new TreeView()`.
func NewTreeView() *TreeView {
	tv := &TreeView{byID: map[string]*TreeNode{}}

	surface := &treeViewWidget{}
	w := &surface.Tree
	w.ExtendBaseWidget(surface)
	w.ChildUIDs = func(uid widget.TreeNodeID) []widget.TreeNodeID {
		children := tv.childrenOf(uid)
		ids := make([]widget.TreeNodeID, len(children))
		for i, c := range children {
			ids[i] = c.id
		}
		return ids
	}
	w.IsBranch = func(uid widget.TreeNodeID) bool {
		if uid == treeRootID {
			return true
		}
		if node, ok := tv.byID[uid]; ok {
			return len(node.Children) > 0
		}
		return false
	}
	w.CreateNode = func(branch bool) fyne.CanvasObject {
		return newSelectionLabel(&tv.ControlBase, func(id string) {
			if tv.byID[id] != nil {
				w.Select(id)
			}
		})
	}
	w.UpdateNode = func(uid widget.TreeNodeID, branch bool, obj fyne.CanvasObject) {
		text := ""
		if node := tv.byID[uid]; node != nil {
			text = node.Text
		}
		obj.(*selectionLabel[string]).update(uid, text)
	}
	w.OnSelected = func(uid widget.TreeNodeID) {
		tv.selected = tv.byID[uid]
		tv.NodeSelected.Fire(tv, EventArgs{})
	}

	tv.w = w
	tv.initGuarded(surface, &surface.inputGuard, 200, 200)
	return tv
}

func (tv *TreeView) childrenOf(uid widget.TreeNodeID) []*TreeNode {
	if uid == treeRootID {
		return tv.Nodes
	}
	if node, ok := tv.byID[uid]; ok {
		return node.Children
	}
	return nil
}

// AddNode mirrors `treeView.Nodes.Add(text)` when parent is nil, or
// `parent.Nodes.Add(text)` when parent is a node already in this TreeView.
func (tv *TreeView) AddNode(parent *TreeNode, text string) *TreeNode {
	if parent != nil && !tv.contains(parent) {
		return nil
	}
	node := &TreeNode{Text: text, id: nextTreeNodeID(), parent: parent}
	tv.byID[node.id] = node
	if parent == nil {
		tv.Nodes = append(tv.Nodes, node)
	} else {
		parent.Children = append(parent.Children, node)
	}
	tv.refreshNodes()
	return node
}

// SelectedNode mirrors TreeView.SelectedNode (nil when nothing is selected).
func (tv *TreeView) SelectedNode() *TreeNode { return tv.selected }

func (tv *TreeView) contains(node *TreeNode) bool {
	return node != nil && tv.byID[node.id] == node
}

// BeginUpdate batches changes to the node collection. Pair it with EndUpdate.
// Select or expand nodes after the batch to avoid intermediate layout work.
func (tv *TreeView) BeginUpdate() { tv.updateDepth++ }

// EndUpdate refreshes the tree after the outermost batch of node changes.
func (tv *TreeView) EndUpdate() {
	if tv.updateDepth == 0 {
		return
	}
	tv.updateDepth--
	if tv.dirty && tv.updateDepth == 0 {
		tv.refreshNodes()
	}
}

func (tv *TreeView) refreshNodes() {
	if tv.updateDepth != 0 {
		tv.dirty = true
		return
	}
	tv.dirty = false
	tv.w.Refresh()
}

// AddNodes appends siblings in one refresh. Pass nil for root nodes.
// An unknown parent is rejected and leaves the tree unchanged.
func (tv *TreeView) AddNodes(parent *TreeNode, titles ...string) []*TreeNode {
	if len(titles) == 0 || parent != nil && !tv.contains(parent) {
		return nil
	}
	tv.BeginUpdate()
	defer tv.EndUpdate()
	nodes := make([]*TreeNode, len(titles))
	for i, title := range titles {
		nodes[i] = tv.AddNode(parent, title)
	}
	return nodes
}

// SetSelectedNode reveals a node and selects it. Nil clears the selection.
// It returns false for a node outside this tree.
func (tv *TreeView) SetSelectedNode(node *TreeNode) bool {
	if node == nil {
		if tv.selected != nil {
			tv.w.UnselectAll()
			tv.selected = nil
			tv.NodeSelected.Fire(tv, EventArgs{})
		}
		return true
	}
	if !tv.contains(node) {
		return false
	}
	if tv.selected == node {
		tv.w.ScrollTo(node.id)
	} else {
		tv.w.Select(node.id)
	}
	return true
}

// SetNodeText replaces a caption without changing the node's identity.
func (tv *TreeView) SetNodeText(node *TreeNode, text string) bool {
	if !tv.contains(node) {
		return false
	}
	if node.Text != text {
		node.Text = text
		tv.refreshNodes()
	}
	return true
}

// ExpandAll shows the children of every branch.
func (tv *TreeView) ExpandAll() { tv.w.OpenAllBranches() }

// CollapseAll closes all branches without removing their children.
func (tv *TreeView) CollapseAll() { tv.w.CloseAllBranches() }

// Expanded reports whether the node belongs to this tree and is open.
func (tv *TreeView) Expanded(node *TreeNode) bool {
	return tv.contains(node) && len(node.Children) > 0 && tv.w.IsBranchOpen(node.id)
}

// SetExpanded opens or closes a branch. It ignores leaves and unknown nodes.
func (tv *TreeView) SetExpanded(node *TreeNode, expanded bool) {
	if !tv.contains(node) || len(node.Children) == 0 || tv.Expanded(node) == expanded {
		return
	}
	if expanded {
		tv.w.OpenBranch(node.id)
	} else {
		tv.w.CloseBranch(node.id)
	}
}

// RemoveNode removes the node and its descendants. Removing the selected
// node, or any of its ancestors, clears the selection.
func (tv *TreeView) RemoveNode(node *TreeNode) bool {
	if !tv.contains(node) {
		return false
	}
	siblings := &tv.Nodes
	if node.parent != nil {
		siblings = &node.parent.Children
	}
	i := slices.Index(*siblings, node)
	if i < 0 {
		return false
	}
	*siblings = slices.Delete(*siblings, i, i+1)
	node.parent = nil
	tv.forgetNode(node)
	if tv.selected != nil && !tv.contains(tv.selected) {
		tv.SetSelectedNode(nil)
	}
	tv.refreshNodes()
	return true
}

func (tv *TreeView) forgetNode(node *TreeNode) {
	if !tv.contains(node) {
		return
	}
	delete(tv.byID, node.id)
	for _, child := range node.Children {
		tv.forgetNode(child)
	}
}

// Clear removes all nodes, selection and expansion state.
func (tv *TreeView) Clear() {
	tv.w.ScrollToTop()
	tv.Nodes = nil
	clear(tv.byID)
	tv.w.CloseAllBranches()
	tv.SetSelectedNode(nil)
}
