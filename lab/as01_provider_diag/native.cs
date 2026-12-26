using System;
using System.Diagnostics;
using System.IO;
using System.Runtime.InteropServices;
using System.Windows.Forms;
public static class ZvxProviderFixture {
    [DllImport("user32.dll",CharSet=CharSet.Unicode,ExactSpelling=true,SetLastError=true)] static extern IntPtr CreateWindowExW(uint ex,string cls,string name,uint style,int x,int y,int w,int h,IntPtr parent,IntPtr menu,IntPtr instance,IntPtr param);
    [STAThread] public static int Main(string[] args) {
        if(args.Length!=1)return 2;
        var form=new Form { Text="ZEUVORYX provider diagnostic native", Width=540, Height=300 };
        var edit=new TextBox { Name="ZvxWinFormsEdit", AccessibleName="ZvxWinFormsEdit", Text="ZVX_UIA_WINFORMS_TEXT", Left=10,Top=10,Width=350 };
        var button=new Button { Name="ZvxWinFormsButton", AccessibleName="ZvxWinFormsButton", Text="ZVX_UIA_WINFORMS_BUTTON", Left=10,Top=45,Width=250 };
        form.Controls.Add(edit);form.Controls.Add(button);
        form.Shown += delegate {
            IntPtr ne=CreateWindowExW(0,"EDIT","ZVX_UIA_NATIVE_TEXT",0x50810080,10,90,350,25,form.Handle,(IntPtr)101,IntPtr.Zero,IntPtr.Zero);
            IntPtr nb=CreateWindowExW(0,"BUTTON","ZVX_UIA_NATIVE_BUTTON",0x50010000,10,125,250,30,form.Handle,(IntPtr)102,IntPtr.Zero,IntPtr.Zero);
            if(ne==IntPtr.Zero||nb==IntPtr.Zero)throw new System.ComponentModel.Win32Exception(Marshal.GetLastWin32Error());
            using(var f=new FileStream(args[0],FileMode.CreateNew,FileAccess.Write,FileShare.None))
            using(var writer=new StreamWriter(f)){
                writer.WriteLine("pid="+Process.GetCurrentProcess().Id);writer.WriteLine("root="+form.Handle.ToInt64());
                writer.WriteLine("winforms_edit="+edit.Handle.ToInt64());writer.WriteLine("winforms_button="+button.Handle.ToInt64());
                writer.WriteLine("native_edit="+ne.ToInt64());writer.WriteLine("native_button="+nb.ToInt64());
            }
        };
        Application.Run(form);return 0;
    }
}
